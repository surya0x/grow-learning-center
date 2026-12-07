package seeders

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	"app/support/security"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

// database seeds the demo accounts, one class, one 5-question tryout package
// and one unpaid invoice. The demo password comes from .demo-password
// (0600) in the project root and is never printed.
func database(ctx context.Context) error {
	rawPass, err := readDemoPassword()
	if err != nil {
		return fmt.Errorf("read demo password: %w", err)
	}
	demoPassword := strings.TrimSpace(string(rawPass))
	hash, err := security.HashPassword(demoPassword)
	if err != nil {
		return err
	}

	seedUser := func(name, email, role string, parentID *int64) (int64, string, error) {
		publicID := security.NewUUIDv7()
		var id int64
		err := db.SelectOneInto(ctx, &id, `insert into users
			(public_id, name, email, password, role, parent_id, nik_enc, phone_enc, address_enc, created_at, updated_at)
			values (?, ?, ?, ?, ?, ?, ?, ?, ?, now(), now())
			on conflict (email) do update set password = excluded.password, role = excluded.role, parent_id = excluded.parent_id
			returning id`,
			publicID, name, email, hash, role, parentID,
			security.MustEncrypt("3171010000000001"), security.MustEncrypt("081200000001"), security.MustEncrypt("Jl. Contoh No. 1, Tangerang"))
		return id, publicID, err
	}

	adminID, _, err := seedUser("Admin Grow", "admin@grow.local", "admin", nil)
	if err != nil {
		return err
	}
	teacherID, _, err := seedUser("Bu Guru", "guru@grow.local", "teacher", nil)
	if err != nil {
		return err
	}
	student1ID, student1Public, err := seedUser("Murid Satu", "murid1@grow.local", "student", nil)
	if err != nil {
		return err
	}
	if _, _, err := seedUser("Murid Dua", "murid2@grow.local", "student", nil); err != nil {
		return err
	}
	parentID, _, err := seedUser("Ortu Satu", "ortu@grow.local", "parent", nil)
	if err != nil {
		return err
	}
	// Link the parent to the first student.
	if _, err := db.Exec(ctx, "update users set parent_id = ? where id = ?", parentID, student1ID); err != nil {
		return err
	}

	var classID int64
	classPublic := ""
	if err := db.SelectOneInto(ctx, &classID, "select id from classes where name = 'Kelas 7A' limit 1"); err != nil {
		classPublic = security.NewUUIDv7()
		if err := db.SelectOneInto(ctx, &classID, `insert into classes (public_id, name, teacher_id, capacity, created_at, updated_at)
			values (?, 'Kelas 7A', ?, 30, now(), now()) returning id`, classPublic, teacherID); err != nil {
			return err
		}
	} else {
		classPublic, _ = classPublicID(ctx, classID)
	}
	_, _ = db.Exec(ctx, `insert into schedules (public_id, class_id, day_of_week, start_time, end_time, created_at, updated_at)
		select ?, ?, 1, '08:00', '09:30', now(), now()
		where not exists (select 1 from schedules where class_id = ?)`,
		security.NewUUIDv7(), classID, classID)
	_, _ = db.Exec(ctx, `insert into modules (public_id, class_id, title, content_sanitized, created_at, updated_at)
		select ?, ?, 'Matematika Dasar: Bilangan Bulat', '<p>Modul pengantar bilangan bulat.</p>', now(), now()
		where not exists (select 1 from modules where class_id = ?)`,
		security.NewUUIDv7(), classID, classID)

	var packageID int64
	packagePublic := ""
	if err := db.SelectOneInto(ctx, &packageID, "select id from exam_packages where title = 'Tryout Matematika Dasar' limit 1"); err != nil {
		packagePublic = security.NewUUIDv7()
		if err := db.SelectOneInto(ctx, &packageID, `insert into exam_packages (public_id, class_id, title, duration_seconds, created_at, updated_at)
			values (?, ?, 'Tryout Matematika Dasar', 3600, now(), now()) returning id`, packagePublic, classID); err != nil {
			return err
		}
	} else {
		packagePublic, _ = packagePublicID(ctx, packageID)
	}

	type q struct {
		stem, correct, explanation string
		options                    [][2]string
	}
	questions := []q{
		{"Berapakah 7 + 8?", "B", "7 + 8 = 15.", [][2]string{{"A", "13"}, {"B", "15"}, {"C", "16"}, {"D", "17"}, {"E", "14"}}},
		{"Berapakah 12 x 3?", "C", "12 x 3 = 36.", [][2]string{{"A", "32"}, {"B", "34"}, {"C", "36"}, {"D", "38"}, {"E", "30"}}},
		{"Berapakah 20 - 9?", "A", "20 - 9 = 11.", [][2]string{{"A", "11"}, {"B", "12"}, {"C", "9"}, {"D", "10"}, {"E", "13"}}},
		{"Berapakah 45 : 5?", "D", "45 : 5 = 9.", [][2]string{{"A", "6"}, {"B", "7"}, {"C", "8"}, {"D", "9"}, {"E", "10"}}},
		{"Berapakah 6 x 7?", "B", "6 x 7 = 42.", [][2]string{{"A", "40"}, {"B", "42"}, {"C", "44"}, {"D", "46"}, {"E", "48"}}},
	}
	for i, qq := range questions {
		opts := make([]map[string]string, 0, len(qq.options))
		for _, o := range qq.options {
			opts = append(opts, map[string]string{"key": o[0], "text": o[1]})
		}
		optsJSON, _ := json.Marshal(opts)
		_, _ = db.Exec(ctx, `insert into questions (public_id, package_id, stem, options, correct_key, explanation, difficulty, created_at, updated_at)
			select ?, ?, ?, ?::jsonb, ?, ?, 'easy', now(), now()
			where not exists (select 1 from questions where package_id = ? and stem = ?)`,
			security.NewUUIDv7(), packageID, security.SanitizeHTML(qq.stem), string(optsJSON),
			qq.correct, security.SanitizeHTML(qq.explanation), packageID, qq.stem)
		_ = i
	}

	_, _ = db.Exec(ctx, `insert into invoices (public_id, user_id, amount, status, due_date, created_at, updated_at)
		select ?, ?, 500000, 'UNPAID', current_date + interval '30 days', now(), now()
		where not exists (select 1 from invoices where user_id = ? and status = 'UNPAID')`,
		security.NewUUIDv7(), parentID, parentID)

	_ = adminID
	_ = student1Public
	_ = packagePublic
	return nil
}

func readDemoPassword() ([]byte, error) {
	for _, p := range []string{".demo-password", "../../.demo-password"} {
		if raw, err := os.ReadFile(p); err == nil {
			return raw, nil
		}
	}
	if f := os.Getenv("DEMO_PASSWORD_FILE"); f != "" {
		return os.ReadFile(f)
	}
	return nil, fmt.Errorf("demo password file not found")
}

func classPublicID(ctx context.Context, id int64) (string, error) {
	var pub string
	err := db.SelectOneInto(ctx, &pub, "select public_id from classes where id = ?", id)
	return pub, err
}

func packagePublicID(ctx context.Context, id int64) (string, error) {
	var pub string
	err := db.SelectOneInto(ctx, &pub, "select public_id from exam_packages where id = ?", id)
	return pub, err
}
