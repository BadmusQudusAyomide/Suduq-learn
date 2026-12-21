import pg from 'pg'
const { Pool } = pg
export const pool = new Pool({ connectionString: process.env.DATABASE_URL ?? 'postgres://postgres:postgres@127.0.0.1:5432/examprep', max: 10 })
export async function withUser<T>(userId: string, work: (client: pg.PoolClient) => Promise<T>) { const client = await pool.connect(); try { await client.query('BEGIN'); await client.query("SELECT set_config('app.user_id', $1, true)", [userId]); const result = await work(client); await client.query('COMMIT'); return result } catch (error) { await client.query('ROLLBACK'); throw error } finally { client.release() } }
