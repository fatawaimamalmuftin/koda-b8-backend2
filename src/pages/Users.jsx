import { useEffect, useState } from "react";
import getUsers from "../services/user.services";

export default function Users() {
    const [users, setUsers] = useState([])

    useEffect(() => {
        async function load() {
            try {
                const data = await getUsers()
                console.log("hasil load :", data)
                setUsers(data)
            } catch (err) {
                return console.log("Error : ", err)
            }
        }
        load()
    }, [])

    return (
        <div>
            <h1>Data users psql</h1>

            <div>
                {JSON.stringify(users)}
            </div>
        </div>
    )
}