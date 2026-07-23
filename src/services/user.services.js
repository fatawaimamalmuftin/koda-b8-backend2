import api from "../API/axios";

export async function getUsers() {
    const res = await api.get("/users", {
        headers: {
            Authorization: "hallo",
        },
    });

    return res.data.results;
}

export async function createUser(user) {
    const formData = new FormData();

    formData.append("email", user.email);
    formData.append("pass", user.pass);

    const res = await api.post("/register", formData);

    return res.data;
}

export async function uploadProfile(id, profile) {
    const formData = new FormData();

    formData.append("profile", profile);

    const res = await api.patch(
        `/users/${id}/profile`,
        formData,
        {
            headers: {
                Authorization: "hallo",
            },
        }
    );

    return res.data;
}