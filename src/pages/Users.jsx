import { useEffect, useState } from "react";
import api from "../API/axios";

export default function Users() {
    const [users, setUsers] = useState([])

    useEffect(() => {
        async function getUsers() {
            try {
                const res = await api.get("/users", {
                    headers: {
                        Authorization: "hallo"
                    }
                })
                console.log("results: ", res.data.results)
                setUsers(res.data.results)
            } catch (error) {
                console.log(error)
            }
        }
        getUsers()
    }, [])

    return (
        <div>
            <h1>Data users psql</h1>

            <div>
                {JSON.stringify(users, null, 2)}
            </div>
        </div>
    )
}