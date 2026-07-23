import api from "../API/axios";

export default async function getUsers() {
    const res = await api.get("/users", {
        headers: {
            Authorization: "hallo"
        }
    })
    return res.data.results;
}