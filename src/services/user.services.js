import api from "../API/axios";

export default async function getUsers() {
    try {
        const res = await api.get("/users", {
            headers: {
                Authorization: "hallo"
            }
        })
        return res.data.results;
    } catch (err) {
        return console.log("error : ", err)
    }
}