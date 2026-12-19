import { useEffect } from 'react'
import { LandingFooter } from './footer'
import { Hero, Nav } from './hero'
import { Cta, Features, HowItWorks, Roles, Rules } from './sections'

export function Landing() {
  useEffect(() => {
    const root = document.documentElement
    root.classList.add('motion-safe:scroll-smooth')
    return () => root.classList.remove('motion-safe:scroll-smooth')
  }, [])

  return (
    <div className='min-h-svh overflow-x-clip bg-background text-fg'>
      <Nav />
      <main id='content'>
        <Hero />
        <HowItWorks />
        <Features />
        <Roles />
        <Rules />
        <Cta />
      </main>
      <LandingFooter />
    </div>
  )
}
