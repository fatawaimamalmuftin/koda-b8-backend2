import { useState } from "react";
import {
    createUser,
    uploadProfile,
} from "../services/user.services";

export default function UseForm({ onSuccess }) {

    const [email, setEmail] = useState("");
    const [pass, setPass] = useState("");
    const [profile, setProfile] = useState(null);

    async function handleSubmit(e) {
        e.preventDefault();

        try {

            const createRes = await createUser({
                email,
                pass,
            });

            if (profile) {
                await uploadProfile(
                    createRes.results.id,
                    profile
                );
            }

            setEmail("");
            setPass("");
            setProfile(null);

            onSuccess();

        } catch (err) {
            console.log(err);
            alert("Gagal membuat user");
        }
    }

    return (
        <form
            onSubmit={handleSubmit}
            className="space-y-4"
        >

            <div>
                <label className="mb-1 block">
                    Email
                </label>

                <input
                    type="email"
                    placeholder="example@mail.com"
                    value={email}
                    onChange={(e) =>
                        setEmail(e.target.value)
                    }
                    className="w-full rounded border p-2"
                    required
                />
            </div>

            <div>
                <label className="mb-1 block">
                    Password
                </label>

                <input
                    type="password"
                    placeholder="******"
                    value={pass}
                    onChange={(e) =>
                        setPass(e.target.value)
                    }
                    className="w-full rounded border p-2"
                    required
                />
            </div>

            <div>
                <label className="mb-1 block">
                    Profile
                </label>

                <input
                    type="file"
                    accept="image/*"
                    onChange={(e) =>
                        setProfile(e.target.files[0])
                    }
                    className="w-full rounded border p-2"
                />
            </div>

            <button
                type="submit"
                className="w-full rounded bg-green-600 py-2 text-white hover:bg-green-700"
            >
                Simpan
            </button>

        </form>
    );
}