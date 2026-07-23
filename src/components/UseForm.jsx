import { useState } from "react";


export default function UseForm() {
    const [email, setEmail] = useState("")
    const [pass, setPass] = useState("")

    return (
        <div className="mb-6 rounded-lg border bg-gray-50 p-4">
            <h2 className="mb-4 text-xl font-semibold">Tambah User</h2>

            <div className="mb-4">
                <label className="mb-1 block">Email</label>
                <input placeholder="example@mail.com" type="email" value={email} onChange={(e) => setEmail(e.target.value)} className="w-full rounded border p-2" />
            </div>

            <div className="mb-4">
                <label className="mb-1 block">Password</label>
                <input placeholder="Input here" type="password" value={pass} onChange={(e) => setPass(e.target.value)} className="w-full rounded border p-2" />
            </div>

            <button className="rounded bg-green-600 px-4 py-2 text-white hover:bg-green-700">Simpan</button>
        </div>
    )
}