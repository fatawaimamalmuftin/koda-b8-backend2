import { useState } from "react";
import { createUser } from "../services/user.services";

export default function UseForm({ onSuccess }) {
    const [email, setEmail] = useState("");
    const [pass, setPass] = useState("");

    async function handleSubmit(e) {
        e.preventDefault();

        try {
            const res = await createUser({
                email,
                pass,
            });

            console.log(res);

            setEmail("");
            setPass("");

            onSuccess();
        } catch (err) {
            console.log(err);
            alert("Gagal menambah user");
        }
    }

    return (
        <form onSubmit={handleSubmit}>
            <div className="mb-4">
                <label className="mb-2 block">
                    Email
                </label>

                <input
                    type="email"
                    placeholder="example@mail.com"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    className="w-full rounded border p-2"
                    required
                />
            </div>

            <div className="mb-4">
                <label className="mb-2 block">
                    Password
                </label>

                <input
                    type="password"
                    placeholder="********"
                    value={pass}
                    onChange={(e) => setPass(e.target.value)}
                    className="w-full rounded border p-2"
                    required
                />
            </div>

            <div className="flex justify-end gap-2">

                <button
                    type="submit"
                    className="rounded bg-green-600 px-4 py-2 text-white hover:bg-green-700"
                >
                    Simpan
                </button>

            </div>
        </form>
    );
}