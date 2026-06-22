'use client'

import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { Users, Calendar, DollarSign, Activity } from 'lucide-react'

function StatCard({ icon: Icon, label, value, color }: { icon: any; label: string; value: string; color: string }) {
  return (
    <div className="bg-white rounded-xl p-6 border shadow-sm">
      <div className="flex items-center gap-4">
        <div className={`p-3 rounded-lg ${color}`}>
          <Icon className="h-6 w-6 text-white" />
        </div>
        <div>
          <p className="text-sm text-gray-500">{label}</p>
          <p className="text-2xl font-bold">{value}</p>
        </div>
      </div>
    </div>
  )
}

export default function DashboardPage() {
  const { data: patients } = useQuery({
    queryKey: ['patients'],
    queryFn: () => api.get<{ data: any[] }>('/patients'),
  })

  const today = new Date().toISOString().split('T')[0]
  const { data: appointments } = useQuery({
    queryKey: ['appointments', today],
    queryFn: () => api.get<{ data: any[] }>('/appointments', { date: today }),
  })

  const { data: invoices } = useQuery({
    queryKey: ['invoices'],
    queryFn: () => api.get<{ data: { items: any[] } }>('/invoices'),
  })

  const totalPatients = patients?.data?.length || 0
  const todayAppointments = appointments?.data?.length || 0
  const totalRevenue = invoices?.data?.items?.reduce((sum: number, inv: any) => sum + (inv.total || 0), 0) || 0
  const pendingInvoices = invoices?.data?.items?.filter((i: any) => i.status === 'unpaid').length || 0

  return (
    <div>
      <h1 className="text-2xl font-bold mb-6">Dashboard</h1>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4 mb-8">
        <StatCard icon={Users} label="Total Pasien" value={totalPatients.toString()} color="bg-blue-500" />
        <StatCard icon={Calendar} label="Janji Temu Hari Ini" value={todayAppointments.toString()} color="bg-green-500" />
        <StatCard icon={DollarSign} label="Pendapatan" value={`Rp ${totalRevenue.toLocaleString()}`} color="bg-yellow-500" />
        <StatCard icon={Activity} label="Tagihan Tertunda" value={pendingInvoices.toString()} color="bg-red-500" />
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <div className="bg-white rounded-xl p-6 border shadow-sm">
          <h2 className="font-semibold mb-4">Janji Temu Hari Ini</h2>
          {appointments?.data?.length === 0 ? (
            <p className="text-gray-500 text-sm">Tidak ada janji temu hari ini</p>
          ) : (
            <div className="space-y-3">
              {appointments?.data?.slice(0, 5).map((appt: any) => (
                <div key={appt.id} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                  <div>
                    <p className="font-medium text-sm">{appt.patient_name}</p>
                    <p className="text-xs text-gray-500">{appt.doctor_name}</p>
                  </div>
                  <span className={`text-xs px-2 py-1 rounded-full ${
                    appt.status === 'completed' ? 'bg-green-100 text-green-700' :
                    appt.status === 'in_consultation' ? 'bg-blue-100 text-blue-700' :
                    'bg-yellow-100 text-yellow-700'
                  }`}>
                    {appt.status === 'waiting' ? 'Menunggu' :
                     appt.status === 'checked_in' ? 'Check-in' :
                     appt.status === 'in_consultation' ? 'Diperiksa' :
                     appt.status === 'completed' ? 'Selesai' : appt.status}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="bg-white rounded-xl p-6 border shadow-sm">
          <h2 className="font-semibold mb-4">Tagihan Terbaru</h2>
          {invoices?.data?.items?.length === 0 ? (
            <p className="text-gray-500 text-sm">Belum ada tagihan</p>
          ) : (
            <div className="space-y-3">
              {invoices?.data?.items?.slice(0, 5).map((inv: any) => (
                <div key={inv.id} className="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
                  <div>
                    <p className="font-medium text-sm">{inv.patient_name}</p>
                    <p className="text-xs text-gray-500">{inv.invoice_number}</p>
                  </div>
                  <div className="text-right">
                    <p className="text-sm font-medium">Rp {(inv.total || 0).toLocaleString()}</p>
                    <span className={`text-xs px-2 py-1 rounded-full ${
                      inv.status === 'paid' ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'
                    }`}>
                      {inv.status === 'paid' ? 'Lunas' : 'Belum Bayar'}
                    </span>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
