import type { AuditLogRecord } from "@/types/records";
import { day } from "./state";

export const mockAuditLog = (t: number): AuditLogRecord[] => [
    {
        id: 1023,
        created_at: t - 60,
        event: "login_failed",
        user_id: null,
        username: "mallory",
        address: "203.0.113.7",
        details: { reason: "unknown user" },
    },
    {
        id: 1022,
        created_at: t - 3600,
        event: "login_locked",
        user_id: 2,
        username: "jane",
        address: "198.51.100.4",
        details: { attempts: 5, until: t - 3000 },
    },
    {
        id: 1021,
        created_at: t - 2 * 3600,
        event: "password_changed",
        user_id: 1,
        username: "admin",
        address: "127.0.0.1",
        details: {},
    },
    ...Array.from({ length: 20 }, (_, i) => ({
        id: 1020 - i,
        created_at: t - (i + 1) * day,
        event: "login",
        user_id: 1,
        username: "admin",
        address: "127.0.0.1",
        details: { method: i % 2 === 0 ? "password" : "passkey" },
    })),
];
