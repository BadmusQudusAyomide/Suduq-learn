import { createApp } from './app'
const port = Number(process.env.PORT ?? 8787)
createApp().listen(port, () => console.log(`ExamPrep API listening on http://127.0.0.1:${port}`))
