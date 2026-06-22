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
import { Search, Plus } from 'lucide-react'

export default function PatientsPage() {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({
    nik: '', name: '', birth_place: '', birth_date: '', gender: 'L',
    address: '', city: '', province: '', phone: '', email: '',
    blood_type: '', bpjs_id: '', allergies: '',
  })

  const { data, isLoading } = useQuery({
    queryKey: ['patients', search],
    queryFn: () => api.get<{ data: any[] }>('/patients', search ? { q: search } : undefined),
  })

  const createMutation = useMutation({
    mutationFn: (body: any) => api.post('/patients', body),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['patients'] })
      toast.success('Pasien berhasil ditambahkan')
      setShowForm(false)
      setForm({ nik: '', name: '', birth_place: '', birth_date: '', gender: 'L', address: '', city: '', province: '', phone: '', email: '', blood_type: '', bpjs_id: '', allergies: '' })
    },
    onError: (err: any) => toast.error(err.message),
  })

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    createMutation.mutate(form)
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold">Manajemen Pasien</h1>
        <Button onClick={() => setShowForm(true)}>
          <Plus className="h-4 w-4 mr-2" /> Tambah Pasien
        </Button>
      </div>

      <div className="relative mb-4">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
        <Input
          placeholder="Cari pasien (nama, NIK, no RM)..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="pl-10"
        />
      </div>

      {showForm && (
        <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4">
          <div className="bg-white rounded-xl p-6 w-full max-w-2xl max-h-[90vh] overflow-y-auto">
            <h2 className="text-lg font-semibold mb-4">Tambah Pasien Baru</h2>
            <form onSubmit={handleSubmit} className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div className="md:col-span-2">
                <Label>NIK *</Label>
                <Input value={form.nik} onChange={(e) => setForm({ ...form, nik: e.target.value })} required />
              </div>
              <div className="md:col-span-2">
                <Label>Nama Lengkap *</Label>
                <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
              </div>
              <div>
                <Label>Tempat Lahir</Label>
                <Input value={form.birth_place} onChange={(e) => setForm({ ...form, birth_place: e.target.value })} />
              </div>
              <div>
                <Label>Tanggal Lahir *</Label>
                <Input type="date" value={form.birth_date} onChange={(e) => setForm({ ...form, birth_date: e.target.value })} required />
              </div>
              <div>
                <Label>Jenis Kelamin</Label>
                <Select
                  options={[{ value: 'L', label: 'Laki-laki' }, { value: 'P', label: 'Perempuan' }]}
                  value={form.gender}
                  onChange={(e) => setForm({ ...form, gender: e.target.value })}
                />
              </div>
              <div>
                <Label>Golongan Darah</Label>
                <Select
                  placeholder="Pilih"
                  options={[
                    { value: 'A', label: 'A' }, { value: 'B', label: 'B' },
                    { value: 'AB', label: 'AB' }, { value: 'O', label: 'O' },
                  ]}
                  value={form.blood_type}
                  onChange={(e) => setForm({ ...form, blood_type: e.target.value })}
                />
              </div>
              <div className="md:col-span-2">
                <Label>Alamat</Label>
                <Input value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} />
              </div>
              <div>
                <Label>Kota</Label>
                <Input value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} />
              </div>
              <div>
                <Label>Provinsi</Label>
                <Input value={form.province} onChange={(e) => setForm({ ...form, province: e.target.value })} />
              </div>
              <div>
                <Label>No. Telepon</Label>
                <Input value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} />
              </div>
              <div>
                <Label>Email</Label>
                <Input type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
              </div>
              <div>
                <Label>No. BPJS</Label>
                <Input value={form.bpjs_id} onChange={(e) => setForm({ ...form, bpjs_id: e.target.value })} />
              </div>
              <div>
                <Label>Alergi</Label>
                <Input value={form.allergies} onChange={(e) => setForm({ ...form, allergies: e.target.value })} />
              </div>
              <div className="md:col-span-2 flex gap-2 justify-end mt-2">
                <Button type="button" variant="outline" onClick={() => setShowForm(false)}>Batal</Button>
                <Button type="submit" disabled={createMutation.isPending}>
                  {createMutation.isPending ? 'Menyimpan...' : 'Simpan'}
                </Button>
              </div>
            </form>
          </div>
        </div>
      )}

      <div className="bg-white rounded-xl border shadow-sm">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>No RM</TableHead>
              <TableHead>NIK</TableHead>
              <TableHead>Nama</TableHead>
              <TableHead>Jenis Kelamin</TableHead>
              <TableHead>No. Telepon</TableHead>
              <TableHead>BPJS</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {isLoading ? (
              <TableRow>
                <TableCell colSpan={6} className="text-center text-gray-500">Memuat data...</TableCell>
              </TableRow>
            ) : data?.data?.length === 0 ? (
              <TableRow>
                <TableCell colSpan={6} className="text-center text-gray-500">Belum ada pasien</TableCell>
              </TableRow>
            ) : (
              data?.data?.map((patient: any) => (
                <TableRow key={patient.id}>
                  <TableCell className="font-medium">{patient.medical_record_no}</TableCell>
                  <TableCell>{patient.nik}</TableCell>
                  <TableCell>{patient.name}</TableCell>
                  <TableCell>{patient.gender === 'L' ? 'Laki-laki' : 'Perempuan'}</TableCell>
                  <TableCell>{patient.phone}</TableCell>
                  <TableCell>{patient.bpjs_id || '-'}</TableCell>
                </TableRow>
              ))
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
