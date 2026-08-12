-- Seed akun admin default (email: admin@klinik.local / password: Admin12345!)
-- Hash di bawah adalah bcrypt cost 10 dari "Admin12345!"
INSERT INTO users (nama, email, password_hash, role)
VALUES (
    'Administrator Klinik',
    'admin@klinik.local',
    '$2a$10$62ZVluPa.4eUEAfFZ95n8eQPjpJ4C55vJE4knLwE.lU6LXowQyKmi',
    'admin'
)
ON CONFLICT (email) DO NOTHING;
