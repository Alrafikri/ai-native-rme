'use client'

import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { toast } from 'sonner'
import { Plus } from 'lucide-react'

export default function AppointmentsPage() {
  const queryClient = useQueryClient()
  const today = new Date().toISOString().split('T')[0]
  const [date, setDate] = useState(today)
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({
    patient_id: '', doctor_id: '', appointment_time: '', complaint: '',
  })

  const { data: appointments } = useQuery({
    queryKey: ['appointments', date],
    queryFn: () => api.get<{ data: any[] }>('/appointments', { date }),
  })

  const { data: patients } = useQuery({
    queryKey: ['patients'],
    queryFn: () => api.get<{ data: any[] }>('/patients'),
  })

  const { data: doctors } = useQuery({
    queryKey: ['doctors'],
    queryFn: () => api.get<{ data: any[] }>('/doctors'),
  })

  const createMutation = useMutation({
    mutationFn: (body: any) => api.post('/appointments', body),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['appointments'] })
      toast.success('Janji temu berhasil dibuat')
      setShowForm(false)
    },
    onError: (err: any) => toast.error(err.message),
  })

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    createMutation.mutate({
      ...form,
      appointment_time: new Date(form.appointment_time).toISOString(),
    })
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold">Janji Temu</h1>
        <Button onClick={() => setShowForm(true)}>
          <Plus className="h-4 w-4 mr-2" /> Buat Janji
        </Button>
      </div>

      <div className="mb-4">
        <Input
          type="date"
          value={date}
          onChange={(e) => setDate(e.target.value)}
          className="w-48"
        />
      </div>

      {showForm && (
        <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4">
          <div className="bg-white rounded-xl p-6 w-full max-w-lg">
            <h2 className="text-lg font-semibold mb-4">Buat Janji Temu Baru</h2>
            <form onSubmit={handleSubmit} className="space-y-4">
              <div>
                <Label>Pasien</Label>
                <Select
                  placeholder="Pilih pasien"
                  options={(patients?.data || []).map((p: any) => ({ value: p.id, label: `${p.name} (${p.nik})` }))}
                  value={form.patient_id}
                  onChange={(e) => setForm({ ...form, patient_id: e.target.value })}
                />
              </div>
              <div>
                <Label>Dokter</Label>
                <Select
                  placeholder="Pilih dokter"
                  options={(doctors?.data || []).map((d: any) => ({ value: d.id, label: d.name }))}
                  value={form.doctor_id}
                  onChange={(e) => setForm({ ...form, doctor_id: e.target.value })}
                />
              </div>
              <div>
                <Label>Waktu</Label>
                <Input
                  type="datetime-local"
                  value={form.appointment_time}
                  onChange={(e) => setForm({ ...form, appointment_time: e.target.value })}
                  required
                />
              </div>
              <div>
                <Label>Keluhan</Label>
                <Input
                  value={form.complaint}
                  onChange={(e) => setForm({ ...form, complaint: e.target.value })}
                />
              </div>
              <div className="flex gap-2 justify-end">
                <Button type="button" variant="outline" onClick={() => setShowForm(false)}>Batal</Button>
                <Button type="submit" disabled={createMutation.isPending}>Simpan</Button>
              </div>
            </form>
          </div>
        </div>
      )}

      <div className="bg-white rounded-xl border shadow-sm">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>Antrian</TableHead>
              <TableHead>Pasien</TableHead>
              <TableHead>Dokter</TableHead>
              <TableHead>Waktu</TableHead>
              <TableHead>Keluhan</TableHead>
              <TableHead>Status</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {appointments?.data?.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} className="text-center text-gray-500">
                  Tidak ada janji temu untuk tanggal ini
                </TableCell>
              </TableRow>
            ) : (
              appointments?.data?.map((appt: any) => (
                <TableRow key={appt.id}>
                  <TableCell className="font-medium">{appt.queue_number}</TableCell>
                  <TableCell>{appt.patient_name}</TableCell>
                  <TableCell>{appt.doctor_name}</TableCell>
                  <TableCell>{new Date(appt.appointment_time).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })}</TableCell>
                  <TableCell className="max-w-[200px] truncate">{appt.complaint}</TableCell>
                  <TableCell>
                    <span className={`text-xs px-2 py-1 rounded-full ${
                      appt.status === 'completed' ? 'bg-green-100 text-green-700' :
                      appt.status === 'in_consultation' ? 'bg-blue-100 text-blue-700' :
                      appt.status === 'checked_in' ? 'bg-purple-100 text-purple-700' :
                      'bg-yellow-100 text-yellow-700'
                    }`}>
                      {appt.status === 'waiting' ? 'Menunggu' :
                       appt.status === 'checked_in' ? 'Check-in' :
                       appt.status === 'in_consultation' ? 'Diperiksa' :
                       appt.status === 'completed' ? 'Selesai' : appt.status}
                    </span>
                  </TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
