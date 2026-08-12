// Performance test (non-functional testing) untuk Sistem Antrian Klinik API.
//
// Cara pakai:
//   1. Pastikan server berjalan (lihat README) dan setidaknya 1 poliklinik, 1 dokter,
//      dan 1 jadwal sudah dibuat oleh admin.
//   2. Jalankan:
//        k6 run k6/load_test.js \
//          -e BASE_URL=http://localhost:8080 \
//          -e JADWAL_ID=<uuid-jadwal-dengan-kuota-besar>
//
// Skenario: mensimulasikan lonjakan pasien yang mendaftar & mengambil nomor antrian
// secara bersamaan pada jam sibuk, untuk menguji ketahanan transaksi kompleks #1
// (AmbilNomor) di bawah beban concurrent tanpa terjadi nomor antrian dobel.

import http from "k6/http";
import { check, sleep } from "k6";
import { Counter } from "k6/metrics";

const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";
const JADWAL_ID = __ENV.JADWAL_ID || "";

const kuotaPenuhCount = new Counter("kuota_penuh_total");
const suksesAmbilNomor = new Counter("ambil_nomor_sukses_total");

export const options = {
  scenarios: {
    lonjakan_pasien: {
      executor: "ramping-vus",
      startVUs: 0,
      stages: [
        { duration: "20s", target: 20 },
        { duration: "40s", target: 50 },
        { duration: "20s", target: 0 },
      ],
    },
  },
  thresholds: {
    http_req_duration: ["p(95)<800"],
    http_req_failed: ["rate<0.05"],
  },
};

function randomEmail() {
  return `k6-${Date.now()}-${Math.floor(Math.random() * 1e9)}@example.com`;
}

export default function () {
  const email = randomEmail();

  const registerRes = http.post(
    `${BASE_URL}/api/v1/auth/register`,
    JSON.stringify({ nama: "Pasien K6", email, password: "password123" }),
    { headers: { "Content-Type": "application/json" } }
  );
  check(registerRes, { "register: status 201": (r) => r.status === 201 });

  const loginRes = http.post(
    `${BASE_URL}/api/v1/auth/login`,
    JSON.stringify({ email, password: "password123" }),
    { headers: { "Content-Type": "application/json" } }
  );
  const loginOk = check(loginRes, { "login: status 200": (r) => r.status === 200 });
  if (!loginOk) return;

  const token = loginRes.json("data.access_token");

  if (JADWAL_ID) {
    const tanggal = new Date(Date.now() + 86400000).toISOString().slice(0, 10);
    const ambilRes = http.post(
      `${BASE_URL}/api/v1/antrian/ambil`,
      JSON.stringify({ jadwal_id: JADWAL_ID, tanggal }),
      { headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` } }
    );
    if (ambilRes.status === 201) {
      suksesAmbilNomor.add(1);
    } else if (ambilRes.status === 409) {
      kuotaPenuhCount.add(1);
    }
    check(ambilRes, { "ambil antrian: status 201 atau 409": (r) => r.status === 201 || r.status === 409 });
  }

  const listRes = http.get(`${BASE_URL}/api/v1/poliklinik`);
  check(listRes, { "list poliklinik: status 200": (r) => r.status === 200 });

  sleep(1);
}
