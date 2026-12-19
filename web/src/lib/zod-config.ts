import { z } from 'zod'

// Zod probes for eval with Function(''), which the CSP reports as a violation
// each time.
z.config({ jitless: true })
