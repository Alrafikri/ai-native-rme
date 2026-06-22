'use client'

import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { toast } from 'sonner'
import { Plus, Search } from 'lucide-react'

export default function MedicalRecordsPage() {
  const queryClient = useQueryClient()
  const [searchPatient, setSearchPatient] = useState('')
  const [selectedPatient, setSelectedPatient] = useState<any>(null)
  const [showEncounter, setShowEncounter] = useState(false)
  const [soap, setSoap] = useState({
    subjective: '', objective: '', assessment: '', plan: '',
    diagnosis_code: '', diagnosis_description: '', consultation_fee: 100000,
  })

  const { data: patients } = useQuery({
    queryKey: ['patients-search', searchPatient],
    queryFn: () => api.get<{ data: any[] }>('/patients', searchPatient ? { q: searchPatient } : {}),
  })

  const startEncounterMutation = useMutation({
    mutationFn: (body: any) => api.post('/encounters', body),
    onSuccess: (res: any) => {
      setShowEncounter(true)
      setEncounterId(res.data.id)
      toast.success('Konsultasi dimulai')
    },
    onError: (err: any) => toast.error(err.message),
  })

  const [encounterId, setEncounterId] = useState<string | null>(null)

  const saveSOAPMutation = useMutation({
    mutationFn: (body: any) => api.post(`/encounters/${encounterId}/soap`, body),
    onSuccess: () => toast.success('Rekam medis disimpan'),
    onError: (err: any) => toast.error(err.message),
  })

  const completeMutation = useMutation({
    mutationFn: (body: any) => api.post(`/encounters/${encounterId}/complete`, body),
    onSuccess: () => {
      toast.success('Konsultasi selesai')
      setShowEncounter(false)
      setSelectedPatient(null)
      setEncounterId(null)
      setSoap({ subjective: '', objective: '', assessment: '', plan: '', diagnosis_code: '', diagnosis_description: '', consultation_fee: 100000 })
    },
    onError: (err: any) => toast.error(err.message),
  })

  function startConsultation(patient: any) {
    setSelectedPatient(patient)
    startEncounterMutation.mutate({
      patient_id: patient.id,
      encounter_type: 'new',
    })
  }

  function handleSaveSOAP() {
    if (!encounterId || !selectedPatient) return
    saveSOAPMutation.mutate({
      encounter_id: encounterId,
      patient_id: selectedPatient.id,
      ...soap,
    })
  }

  function handleComplete() {
    completeMutation.mutate({ consultation_fee: soap.consultation_fee })
  }

  return (
    <div>
      <h1 className="text-2xl font-bold mb-6">Rekam Medis</h1>

      {!showEncounter ? (
        <>
          <div className="relative mb-4">
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
            <Input
              placeholder="Cari pasien untuk konsultasi..."
              value={searchPatient}
              onChange={(e) => setSearchPatient(e.target.value)}
              className="pl-10"
            />
          </div>

          <div className="bg-white rounded-xl border shadow-sm">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>No RM</TableHead>
                  <TableHead>NIK</TableHead>
                  <TableHead>Nama</TableHead>
                  <TableHead>Aksi</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {patients?.data?.map((patient: any) => (
                  <TableRow key={patient.id}>
                    <TableCell className="font-medium">{patient.medical_record_no}</TableCell>
                    <TableCell>{patient.nik}</TableCell>
                    <TableCell>{patient.name}</TableCell>
                    <TableCell>
                      <Button size="sm" onClick={() => startConsultation(patient)}>
                        Mulai Konsultasi
                      </Button>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        </>
      ) : (
        <div className="max-w-3xl mx-auto space-y-6">
          <div className="bg-white rounded-xl p-6 border shadow-sm">
            <h2 className="font-semibold mb-2">Pasien: {selectedPatient?.name}</h2>
            <p className="text-sm text-gray-500">No RM: {selectedPatient?.medical_record_no}</p>
          </div>

          <div className="bg-white rounded-xl p-6 border shadow-sm space-y-4">
            <h3 className="font-semibold">SOAP Notes</h3>

            <div>
              <Label>S (Subjective) - Anamnesis</Label>
              <Textarea
                placeholder="Keluhan utama, riwayat penyakit, dll."
                value={soap.subjective}
                onChange={(e) => setSoap({ ...soap, subjective: e.target.value })}
                rows={3}
              />
            </div>
            <div>
              <Label>O (Objective) - Pemeriksaan Fisik</Label>
              <Textarea
                placeholder="Tekanan darah, nadi, suhu, dll."
                value={soap.objective}
                onChange={(e) => setSoap({ ...soap, objective: e.target.value })}
                rows={3}
              />
            </div>
            <div>
              <Label>A (Assessment) - Diagnosis</Label>
              <div className="grid grid-cols-2 gap-2">
                <Input
                  placeholder="Kode ICD-10"
                  value={soap.diagnosis_code}
                  onChange={(e) => setSoap({ ...soap, diagnosis_code: e.target.value })}
                />
                <Input
                  placeholder="Diagnosis"
                  value={soap.diagnosis_description}
                  onChange={(e) => setSoap({ ...soap, diagnosis_description: e.target.value })}
                />
              </div>
              <Textarea
                placeholder="Penilaian medis..."
                className="mt-2"
                value={soap.assessment}
                onChange={(e) => setSoap({ ...soap, assessment: e.target.value })}
                rows={2}
              />
            </div>
            <div>
              <Label>P (Plan) - Rencana Tatalaksana</Label>
              <Textarea
                placeholder="Terapi, resep, rujukan, dll."
                value={soap.plan}
                onChange={(e) => setSoap({ ...soap, plan: e.target.value })}
                rows={3}
              />
            </div>

            <div className="pt-4 border-t flex items-center justify-between">
              <div className="flex items-center gap-2">
                <Label>Biaya Konsultasi</Label>
                <Input
                  type="number"
                  className="w-32"
                  value={soap.consultation_fee}
                  onChange={(e) => setSoap({ ...soap, consultation_fee: Number(e.target.value) })}
                />
              </div>
              <div className="flex gap-2">
                <Button variant="outline" onClick={handleSaveSOAP} disabled={saveSOAPMutation.isPending}>
                  Simpan
                </Button>
                <Button onClick={handleComplete} disabled={completeMutation.isPending}>
                  Selesai & Buat Tagihan
                </Button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  )
}
