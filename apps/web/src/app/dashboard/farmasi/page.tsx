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
import { Search, Plus, Package } from 'lucide-react'

export default function FarmasiPage() {
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({
    name: '', category: 'obat', stock: '0', unit: '', buying_price: '0', selling_price: '0', expiry_date: '', min_stock: '10',
  })

  const { data } = useQuery({
    queryKey: ['inventory'],
    queryFn: () => api.get<{ data: { items: any[]; page: number; total_items: number } }>('/inventory'),
  })

  const createMutation = useMutation({
    mutationFn: (body: any) => api.post('/inventory', body),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['inventory'] })
      toast.success('Item berhasil ditambahkan')
      setShowForm(false)
      setForm({ name: '', category: 'obat', stock: '0', unit: '', buying_price: '0', selling_price: '0', expiry_date: '', min_stock: '10' })
    },
    onError: (err: any) => toast.error(err.message),
  })

  const items = data?.data?.items || []

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    createMutation.mutate({
      name: form.name,
      category: form.category,
      stock: parseInt(form.stock) || 0,
      unit: form.unit,
      buying_price: parseFloat(form.buying_price) || 0,
      selling_price: parseFloat(form.selling_price) || 0,
      expiry_date: form.expiry_date || null,
      min_stock: parseInt(form.min_stock) || 10,
    })
  }

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-2xl font-bold">Farmasi & Inventaris</h1>
        <Button onClick={() => setShowForm(true)}>
          <Plus className="h-4 w-4 mr-2" /> Tambah Item
        </Button>
      </div>

      <div className="relative mb-4">
        <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
        <Input
          placeholder="Cari obat/BMHP/alkes..."
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="pl-10"
        />
      </div>

      {showForm && (
        <div className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4">
          <div className="bg-white rounded-xl p-6 w-full max-w-lg">
            <h2 className="text-lg font-semibold mb-4">Tambah Item Baru</h2>
            <form onSubmit={handleSubmit} className="space-y-4">
              <div>
                <Label>Nama Item *</Label>
                <Input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} required />
              </div>
              <div>
                <Label>Kategori *</Label>
                <Select
                  options={[
                    { value: 'obat', label: 'Obat' },
                    { value: 'alkes', label: 'Alkes' },
                    { value: 'bmhp', label: 'BMHP' },
                  ]}
                  value={form.category}
                  onChange={(e) => setForm({ ...form, category: e.target.value })}
                />
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <Label>Stok</Label>
                  <Input type="number" min="0" value={form.stock} onChange={(e) => setForm({ ...form, stock: e.target.value })} />
                </div>
                <div>
                  <Label>Satuan *</Label>
                  <Input value={form.unit} onChange={(e) => setForm({ ...form, unit: e.target.value })} required />
                </div>
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <Label>Harga Beli (Rp)</Label>
                  <Input type="number" min="0" value={form.buying_price} onChange={(e) => setForm({ ...form, buying_price: e.target.value })} />
                </div>
                <div>
                  <Label>Harga Jual (Rp)</Label>
                  <Input type="number" min="0" value={form.selling_price} onChange={(e) => setForm({ ...form, selling_price: e.target.value })} />
                </div>
              </div>
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <Label>Tanggal Kadaluarsa</Label>
                  <Input type="date" value={form.expiry_date} onChange={(e) => setForm({ ...form, expiry_date: e.target.value })} />
                </div>
                <div>
                  <Label>Stok Minimum</Label>
                  <Input type="number" min="0" value={form.min_stock} onChange={(e) => setForm({ ...form, min_stock: e.target.value })} />
                </div>
              </div>
              <div className="flex gap-2 justify-end pt-2">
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
              <TableHead>Nama Item</TableHead>
              <TableHead>Kategori</TableHead>
              <TableHead>Stok</TableHead>
              <TableHead>Satuan</TableHead>
              <TableHead>Harga Jual</TableHead>
              <TableHead>Expired</TableHead>
              <TableHead>Status</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {items.length === 0 ? (
              <TableRow>
                <TableCell colSpan={7} className="text-center text-gray-500">
                  <Package className="h-8 w-8 mx-auto mb-2 text-gray-300" />
                  Belum ada item. Klik &quot;Tambah Item&quot; untuk mulai.
                </TableCell>
              </TableRow>
            ) : (
              items.filter((i: any) =>
                !search || i.name.toLowerCase().includes(search.toLowerCase())
              ).map((item: any) => {
                const isLowStock = item.stock <= item.min_stock
                const isExpired = item.expiry_date && new Date(item.expiry_date) < new Date()
                return (
                  <TableRow key={item.id}>
                    <TableCell className="font-medium">{item.name}</TableCell>
                    <TableCell className="capitalize">{item.category}</TableCell>
                    <TableCell className={isLowStock ? 'text-red-600 font-semibold' : ''}>
                      {item.stock}
                    </TableCell>
                    <TableCell>{item.unit}</TableCell>
                    <TableCell>Rp {(item.selling_price || 0).toLocaleString()}</TableCell>
                    <TableCell>
                      {item.expiry_date ? new Date(item.expiry_date).toLocaleDateString('id-ID') : '-'}
                    </TableCell>
                    <TableCell>
                      <span className={`text-xs px-2 py-1 rounded-full ${
                        isExpired ? 'bg-red-100 text-red-700' :
                        isLowStock ? 'bg-yellow-100 text-yellow-700' :
                        'bg-green-100 text-green-700'
                      }`}>
                        {isExpired ? 'Expired' : isLowStock ? 'Stok Menipis' : 'Tersedia'}
                      </span>
                    </TableCell>
                  </TableRow>
                )
              })
            )}
          </TableBody>
        </Table>
      </div>
    </div>
  )
}
