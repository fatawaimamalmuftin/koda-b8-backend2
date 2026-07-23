import { useEffect, useState } from "react";
import { getUsers } from "../services/user.services";
import UseForm from "../components/UseForm";

export default function Users() {
    const [users, setUsers] = useState([]);
    const [showModal, setShowModal] = useState(false);


    useEffect(() => {
        async function load() {
            try {
                const data = await getUsers();
                console.log("hasil load :", data);
                setUsers(data);
            } catch (err) {
                console.log("Error :", err);
            }
        }
        load();
    }, []);

    async function local() {
        try {
            const data = await getUsers();
            console.log("hasil load :", data);
            setUsers(data);
        } catch (err) {
            console.log("Error :", err);
        }
    }

    return (
        <main className="min-h-screen bg-gray-200 p-8">
            <div className="mx-auto max-w-5xl rounded-lg bg-white p-6 shadow">

                <div className="mb-6 flex items-center justify-between">
                    <h1 className="text-2xl font-bold">
                        Data Users
                    </h1>

                    <button
                        onClick={() => setShowModal(true)}
                        className="rounded bg-blue-600 px-4 py-2 text-white hover:bg-blue-700"
                    >
                        + Tambah User
                    </button>
                </div>

                <table className="w-full border-collapse bg-gray-200">
                    <thead>
                        <tr className="border-b bg-gray-400">
                            <th className="p-3 text-left">ID</th>
                            <th className="p-3 text-left">Profile</th>
                            <th className="p-3 text-left">Email</th>
                            <th className="p-3 text-center">Actions</th>
                        </tr>
                    </thead>

                    <tbody>
                        {users.map((item) => (
                            <tr
                                key={item.id}
                                className="border-b hover:bg-gray-50"
                            >
                                <td className="p-3">
                                    {item.id}
                                </td>

                                <td className="p-3">
                                    {item.profile ? (
                                        <img
                                            src={`http://localhost:8080/${item.profile}`}
                                            alt={item.email}
                                            className="h-12 w-12 rounded-full object-cover"
                                        />
                                    ) : (
                                        <div className="flex h-12 w-12 items-center justify-center rounded-full bg-gray-300">
                                            {item.email.charAt(0).toUpperCase()}
                                        </div>
                                    )}
                                </td>

                                <td className="p-3">
                                    {item.email}
                                </td>

                                <td className="space-x-2 p-3 text-center">
                                    <button className="rounded bg-yellow-500 px-3 py-1 text-white hover:bg-yellow-600">
                                        Edit
                                    </button>

                                    <button className="rounded bg-red-600 px-3 py-1 text-white hover:bg-red-700">
                                        Delete
                                    </button>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>

                {showModal && (
                    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50">

                        <div className="w-full max-w-md rounded-lg bg-white p-6 shadow-lg">

                            <div className="mb-4 flex items-center justify-between">
                                <h2 className="text-xl font-bold">
                                    Tambah User
                                </h2>

                                <button
                                    onClick={() => setShowModal(false)}
                                    className="text-2xl font-bold"
                                >
                                    ×
                                </button>
                            </div>

                            <UseForm
                                onSuccess={() => {
                                    local();
                                    setShowModal(false);
                                }}
                            />

                        </div>

                    </div>
                )}

            </div>
        </main>
    );
}