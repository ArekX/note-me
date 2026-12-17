import type { NotificationRecord } from "@/types/records";

export const getNotificationMessageText = (record: NotificationRecord) => {
    switch (record.data.type) {
        case "reminder-received":
            return `You have a reminder for note "${record.data.payload.title}" from ${record.data.payload.user_name}`;
        case "note-shared":
            return `Note "${record.data.payload.title}" has been shared with you by ${record.data.payload.user_name}`;
        case "group-shared":
            return `Group "${record.data.payload.name}" has been shared with you by ${record.data.payload.user_name}`;
    }
};

export const getNotificationMessageTitle = (record: NotificationRecord) => {
    switch (record.data.type) {
        case "reminder-received":
            return "Reminder";
        case "note-shared":
            return "Note shared with you";
        case "group-shared":
            return "Group shared with you";
    }
};
