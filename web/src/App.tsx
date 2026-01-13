import React, { useEffect, useMemo, useState } from "react";



type SeafoodItem = {
    id: string;
    name: string;
    species: string;
    origin_country: string;
    production_method: string;
    price_per_tonne: number;
    supplier_name: string;
    certification: string;
};

const PRODUCTS_URL = `/products`;

async function fetchJSON<T>(input: RequestInfo, init?: RequestInit): Promise<T> {
    const res = await fetch(input, init);
    const text = await res.text();
    if (!res.ok) {
        // try to show backend message if any
        throw new Error(text || `Request failed: ${res.status}`);
    }
    return text ? (JSON.parse(text) as T) : ({} as T);
}

export default function App() {
    const [items, setItems] = useState<SeafoodItem[]>([]);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string>("");

    // Filters (optional)
    const [idFilter, setIdFilter] = useState("");
    const [minPrice, setMinPrice] = useState<string>("");
    const [maxPrice, setMaxPrice] = useState<string>("");

    // Create
    const [createPayload, setCreatePayload] = useState<SeafoodItem>({
        id: "",
        name: "",
        species: "",
        origin_country: "",
        production_method: "wild",
        price_per_tonne: 0,
        supplier_name: "",
        certification: "None",
    });

    // Update (PATCH)
    const [updateId, setUpdateId] = useState("");
    const [updateFields, setUpdateFields] = useState<Partial<Omit<SeafoodItem, "id">>>({
        name: "",
    });

    // Delete
    const [deleteId, setDeleteId] = useState("");

    const queryString = useMemo(() => {
        const p = new URLSearchParams();
        if (idFilter.trim()) p.set("id", idFilter.trim());
        if (minPrice.trim()) p.set("min_price", minPrice.trim());
        if (maxPrice.trim()) p.set("max_price", maxPrice.trim());
        const s = p.toString();
        return s ? `?${s}` : "";
    }, [idFilter, minPrice, maxPrice]);

    const load = async () => {
        setError("");
        setLoading(true);
        try {
            const data = await fetchJSON<SeafoodItem[]>(`${PRODUCTS_URL}${queryString}`);
            setItems(Array.isArray(data) ? data : []);
        } catch (e: any) {
            setError(e?.message ?? "Failed to load");
        } finally {
            setLoading(false);
        }
    };

    useEffect(() => {
        load();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const onCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        setError("");
        try {
            // basic required checks (frontend only)
            if (!createPayload.id.trim()) throw new Error("Create: id is required");
            if (!createPayload.name.trim()) throw new Error("Create: name is required");

            await fetchJSON<any>(PRODUCTS_URL, {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify({
                    ...createPayload,
                    id: createPayload.id.trim(),
                    name: createPayload.name.trim(),
                }),
            });

            // reset minimal fields
            setCreatePayload((p) => ({ ...p, id: "", name: "" }));
            await load();
        } catch (e: any) {
            setError(e?.message ?? "Create failed");
        }
    };

    const onUpdate = async (e: React.FormEvent) => {
        e.preventDefault();
        setError("");
        try {
            const id = updateId.trim();
            if (!id) throw new Error("Update: id is required");

            // send only non-empty fields (WITHOUT id in body)
            const payload: any = {};
            for (const [k, v] of Object.entries(updateFields)) {
                if (v === undefined) continue;

                if (typeof v === "string") {
                    const t = v.trim();
                    if (t.length === 0) continue;
                    payload[k] = t;
                } else {
                    payload[k] = v;
                }
            }

            if (Object.keys(payload).length === 0) {
                throw new Error("Update: provide at least one field");
            }

            await fetchJSON<any>(`${PRODUCTS_URL}/${encodeURIComponent(id)}`, {
                method: "PATCH",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(payload),
            });

            await load();
        } catch (e: any) {
            setError(e?.message ?? "Update failed");
        }
    };

    const onDelete = async (e: React.FormEvent) => {
        e.preventDefault();
        setError("");
        try {
            const id = deleteId.trim();
            if (!id) throw new Error("Delete: id is required");

            await fetchJSON<any>(`${PRODUCTS_URL}/${encodeURIComponent(id)}`, {
                method: "DELETE",
            });

            setDeleteId("");
            await load();
        } catch (e: any) {
            setError(e?.message ?? "Delete failed");
        }
    };

    return (
        <div style={{ maxWidth: 1100, margin: "0 auto", padding: 16, fontFamily: "system-ui, -apple-system, Segoe UI, Roboto, Arial" }}>
            <header style={{ display: "flex", alignItems: "baseline", justifyContent: "space-between", gap: 12, marginBottom: 12 }}>
                <div>
                    <h1 style={{ margin: 0 }}>Products</h1>
                    <div style={{ opacity: 0.7, fontSize: 13 }}>GET list + filters, POST create, PATCH update, DELETE</div>
                </div>
                <button onClick={load} disabled={loading} style={{ padding: "8px 12px", cursor: "pointer" }}>
                    {loading ? "Loading..." : "Refresh"}
                </button>
            </header>

            {error ? (
                <div style={{ background: "#ffe8e8", border: "1px solid #ffb3b3", padding: 10, marginBottom: 12 }}>
                    <b>Error:</b> {error}
                </div>
            ) : null}

            {/* Filters */}
            <section style={{ border: "1px solid #ddd", borderRadius: 10, padding: 12, marginBottom: 12 }}>
                <div style={{ display: "flex", gap: 12, flexWrap: "wrap", alignItems: "flex-end" }}>
                    <div style={{ flex: "1 1 180px" }}>
                        <label style={{ display: "block", fontSize: 12, opacity: 0.7 }}>Filter by id</label>
                        <input value={idFilter} onChange={(e) => setIdFilter(e.target.value)} placeholder="P001" style={{ width: "100%", padding: 8 }} />
                    </div>

                    <div style={{ width: 160 }}>
                        <label style={{ display: "block", fontSize: 12, opacity: 0.7 }}>Min price</label>
                        <input value={minPrice} onChange={(e) => setMinPrice(e.target.value)} placeholder="1000" style={{ width: "100%", padding: 8 }} />
                    </div>

                    <div style={{ width: 160 }}>
                        <label style={{ display: "block", fontSize: 12, opacity: 0.7 }}>Max price</label>
                        <input value={maxPrice} onChange={(e) => setMaxPrice(e.target.value)} placeholder="2500" style={{ width: "100%", padding: 8 }} />
                    </div>

                    <button
                        onClick={load}
                        disabled={loading}
                        style={{ padding: "8px 12px", cursor: "pointer" }}
                        title="Apply filters"
                    >
                        Apply
                    </button>

                    <button
                        onClick={() => {
                            setIdFilter("");
                            setMinPrice("");
                            setMaxPrice("");
                            // then reload full list
                            setTimeout(load, 0);
                        }}
                        style={{ padding: "8px 12px", cursor: "pointer" }}
                        title="Clear filters"
                    >
                        Clear
                    </button>
                </div>
            </section>

            {/* Table */}
            <section style={{ border: "1px solid #ddd", borderRadius: 10, overflow: "hidden" }}>
                <div style={{ overflowX: "auto" }}>
                    <table style={{ width: "100%", borderCollapse: "collapse" }}>
                        <thead>
                        <tr style={{ background: "#f6f6f6" }}>
                            {["id", "name", "species", "origin_country", "production_method", "price_per_tonne", "supplier_name", "certification"].map((h) => (
                                <th key={h} style={{ textAlign: "left", padding: 10, borderBottom: "1px solid #ddd", fontSize: 13 }}>
                                    {h}
                                </th>
                            ))}
                        </tr>
                        </thead>
                        <tbody>
                        {items.length === 0 ? (
                            <tr>
                                <td colSpan={8} style={{ padding: 12, opacity: 0.7 }}>
                                    {loading ? "Loading..." : "No items"}
                                </td>
                            </tr>
                        ) : (
                            items.map((it) => (
                                <tr key={it.id}>
                                    <td style={{ padding: 10, borderBottom: "1px solid #eee" }}>{it.id}</td>
                                    <td style={{ padding: 10, borderBottom: "1px solid #eee" }}>{it.name}</td>
                                    <td style={{ padding: 10, borderBottom: "1px solid #eee" }}>{it.species}</td>
                                    <td style={{ padding: 10, borderBottom: "1px solid #eee" }}>{it.origin_country}</td>
                                    <td style={{ padding: 10, borderBottom: "1px solid #eee" }}>{it.production_method}</td>
                                    <td style={{ padding: 10, borderBottom: "1px solid #eee" }}>{it.price_per_tonne}</td>
                                    <td style={{ padding: 10, borderBottom: "1px solid #eee" }}>{it.supplier_name}</td>
                                    <td style={{ padding: 10, borderBottom: "1px solid #eee" }}>{it.certification}</td>
                                </tr>
                            ))
                        )}
                        </tbody>
                    </table>
                </div>
            </section>

            {/* CRUD Forms */}
            <section style={{ display: "grid", gridTemplateColumns: "1fr", gap: 12, marginTop: 12 }}>
                {/* Create */}
                <form onSubmit={onCreate} style={{ border: "1px solid #ddd", borderRadius: 10, padding: 12 }}>
                    <h3 style={{ marginTop: 0 }}>Create</h3>
                    <div style={{ display: "grid", gridTemplateColumns: "1fr 2fr", gap: 10 }}>
                        <input
                            value={createPayload.id}
                            onChange={(e) => setCreatePayload((p) => ({ ...p, id: e.target.value }))}
                            placeholder="id (e.g. P010)"
                            style={{ padding: 8 }}
                        />
                        <input
                            value={createPayload.name}
                            onChange={(e) => setCreatePayload((p) => ({ ...p, name: e.target.value }))}
                            placeholder="name"
                            style={{ padding: 8 }}
                        />
                        <input
                            value={createPayload.species}
                            onChange={(e) => setCreatePayload((p) => ({ ...p, species: e.target.value }))}
                            placeholder="species"
                            style={{ padding: 8 }}
                        />
                        <input
                            value={createPayload.origin_country}
                            onChange={(e) => setCreatePayload((p) => ({ ...p, origin_country: e.target.value }))}
                            placeholder="origin_country"
                            style={{ padding: 8 }}
                        />
                        <input
                            value={createPayload.production_method}
                            onChange={(e) => setCreatePayload((p) => ({ ...p, production_method: e.target.value }))}
                            placeholder="production_method (wild/aquaculture)"
                            style={{ padding: 8 }}
                        />
                        <input
                            type="number"
                            value={createPayload.price_per_tonne}
                            onChange={(e) => setCreatePayload((p) => ({ ...p, price_per_tonne: Number(e.target.value) }))}
                            placeholder="price_per_tonne"
                            style={{ padding: 8 }}
                        />
                        <input
                            value={createPayload.supplier_name}
                            onChange={(e) => setCreatePayload((p) => ({ ...p, supplier_name: e.target.value }))}
                            placeholder="supplier_name"
                            style={{ padding: 8 }}
                        />
                        <input
                            value={createPayload.certification}
                            onChange={(e) => setCreatePayload((p) => ({ ...p, certification: e.target.value }))}
                            placeholder="certification"
                            style={{ padding: 8 }}
                        />
                    </div>
                    <div style={{ marginTop: 10, display: "flex", gap: 10 }}>
                        <button type="submit" style={{ padding: "8px 12px", cursor: "pointer" }}>
                            Create
                        </button>
                    </div>
                </form>

                {/* Update */}
                <form onSubmit={onUpdate} style={{ border: "1px solid #ddd", borderRadius: 10, padding: 12 }}>
                    <h3 style={{ marginTop: 0 }}>Update (PATCH)</h3>
                    <div style={{ display: "grid", gridTemplateColumns: "1fr 2fr", gap: 10 }}>
                        <input value={updateId} onChange={(e) => setUpdateId(e.target.value)} placeholder="id (e.g. P010)" style={{ padding: 8 }} />

                        <input
                            value={typeof updateFields.name === "string" ? updateFields.name : ""}
                            onChange={(e) => setUpdateFields((p) => ({ ...p, name: e.target.value }))}
                            placeholder="name (optional)"
                            style={{ padding: 8 }}
                        />

                        <input
                            value={typeof updateFields.species === "string" ? updateFields.species : ""}
                            onChange={(e) => setUpdateFields((p) => ({ ...p, species: e.target.value }))}
                            placeholder="species (optional)"
                            style={{ padding: 8 }}
                        />

                        <input
                            value={typeof updateFields.origin_country === "string" ? updateFields.origin_country : ""}
                            onChange={(e) => setUpdateFields((p) => ({ ...p, origin_country: e.target.value }))}
                            placeholder="origin_country (optional)"
                            style={{ padding: 8 }}
                        />

                        <input
                            value={typeof updateFields.production_method === "string" ? updateFields.production_method : ""}
                            onChange={(e) => setUpdateFields((p) => ({ ...p, production_method: e.target.value }))}
                            placeholder="production_method (optional)"
                            style={{ padding: 8 }}
                        />

                        <input
                            type="number"
                            value={typeof updateFields.price_per_tonne === "number" ? updateFields.price_per_tonne : ""}
                            onChange={(e) => setUpdateFields((p) => ({ ...p, price_per_tonne: e.target.value === "" ? undefined : Number(e.target.value) }))}
                            placeholder="price_per_tonne (optional)"
                            style={{ padding: 8 }}
                        />

                        <input
                            value={typeof updateFields.supplier_name === "string" ? updateFields.supplier_name : ""}
                            onChange={(e) => setUpdateFields((p) => ({ ...p, supplier_name: e.target.value }))}
                            placeholder="supplier_name (optional)"
                            style={{ padding: 8 }}
                        />

                        <input
                            value={typeof updateFields.certification === "string" ? updateFields.certification : ""}
                            onChange={(e) => setUpdateFields((p) => ({ ...p, certification: e.target.value }))}
                            placeholder="certification (optional)"
                            style={{ padding: 8 }}
                        />
                    </div>

                    <div style={{ marginTop: 10, display: "flex", gap: 10 }}>
                        <button type="submit" style={{ padding: "8px 12px", cursor: "pointer" }}>
                            Update
                        </button>
                        <button
                            type="button"
                            style={{ padding: "8px 12px", cursor: "pointer" }}
                            onClick={() => setUpdateFields({ name: "" })}
                        >
                            Clear fields
                        </button>
                    </div>
                </form>

                {/* Delete */}
                <form onSubmit={onDelete} style={{ border: "1px solid #ddd", borderRadius: 10, padding: 12 }}>
                    <h3 style={{ marginTop: 0 }}>Delete</h3>
                    <div style={{ display: "flex", gap: 10, flexWrap: "wrap" }}>
                        <input value={deleteId} onChange={(e) => setDeleteId(e.target.value)} placeholder="id (e.g. P010)" style={{ padding: 8, minWidth: 240 }} />
                        <button type="submit" style={{ padding: "8px 12px", cursor: "pointer" }}>
                            Delete
                        </button>
                    </div>
                </form>
            </section>
        </div>
    );
}