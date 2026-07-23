import api from "../API/axios";

export async function getUsers() {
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

export async function createUser(user) {
    const res = await api.post("/register", user)
    return res.data
}