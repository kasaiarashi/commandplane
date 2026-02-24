'use client'

import { useParams } from 'next/navigation'
import { redirect } from 'next/navigation'

export default function EnvironmentsPage() {
  const params = useParams()
  redirect(`/dashboard/projects/${params.projectId}`)
}
