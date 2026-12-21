export type User = { id: string; email: string; displayName: string; institution: string | null; timezone: string }
export type CourseInput = { code: string; title: string; description?: string | null; creditUnits?: number; lecturerName?: string | null; examAt?: string | null; topics?: string[]; lectureWeeks?: Array<{ weekNumber: number; title: string; notes?: string | null }> }
