'use client'

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Select } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { toast } from 'sonner'

export default function BillingPage() {
  const queryClient = useQueryClient()

  const { data } = useQuery({
    queryKey: ['invoices'],
    queryFn: () => api.get<{ data: { items: any[]; page: number; page_size: number; total_items: number; total_pages: number } }>('/invoices'),
  })

  const payMutation = useMutation({
    mutationFn: ({ id, payment_method }: { id: string; payment_method: string }) =>
      api.post(`/invoices/${id}/pay`, { payment_method }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['invoices'] })
      toast.success('Pembayaran berhasil')
    },
    onError: (err: any) => toast.error(err.message),
  })

  return (
    <div>
      <h1 className="text-2xl font-bold mb-6">Penagihan</h1>

      <div className="bg-white rounded-xl border shadow-sm">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>No. Invoice</TableHead>
              <TableHead>Pasien</TableHead>
              <TableHead>Total</TableHead>
              <TableHead>Metode</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Tanggal</TableHead>
              <TableHead>Aksi</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {data?.data?.items?.length === 0 ? (
              <TableRow>
                <TableCell colSpan={7} className="text-center text-gray-500">
                  Belum ada tagihan
                </TableCell>
              </TableRow>
            ) : (
              data?.data?.items?.map((inv: any) => (
                <TableRow key={inv.id}>
                  <TableCell className="font-medium">{inv.invoice_number}</TableCell>
                  <TableCell>{inv.patient_name}</TableCell>
                  <TableCell>Rp {(inv.total || 0).toLocaleString()}</TableCell>
                  <TableCell className="capitalize">{inv.payment_method || '-'}</TableCell>
                  <TableCell>
                    <span className={`text-xs px-2 py-1 rounded-full ${
                      inv.status === 'paid' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'
                    }`}>
                      {inv.status === 'paid' ? 'Lunas' : 'Belum Bayar'}
                    </span>
                  </TableCell>
                  <TableCell>{new Date(inv.created_at).toLocaleDateString('id-ID')}</TableCell>
                  <TableCell>
                    {inv.status === 'unpaid' && (
                      <div className="flex gap-1">
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => payMutation.mutate({ id: inv.id, payment_method: 'tunai' })}
                        >
                          Tunai
                        </Button>
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => payMutation.mutate({ id: inv.id, payment_method: 'qris' })}
                        >
                          QRIS
                        </Button>
                      </div>
                    )}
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
