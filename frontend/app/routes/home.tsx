import { type LoaderFunctionArgs, type ActionFunctionArgs } from "react-router";
import { useLoaderData, useNavigation, useSearchParams, Form, useActionData, useNavigate } from "react-router";
import { BarChart, Bar, XAxis, YAxis, Tooltip, ResponsiveContainer, Cell, CartesianGrid } from "recharts";
import { Activity, DollarSign, MapPin, ShoppingBag, Calendar, Package, Search, ChevronLeft, ChevronRight, X, Plus, TrendingUp, TrendingDown, Eraser } from "lucide-react";
import { useState, useEffect } from "react";

export const action = async ({ request }: ActionFunctionArgs) => {
    const formData = await request.formData();
    
    const payload = {
        customer_id: formData.get("customer_id"),
        seller_id: formData.get("seller_id"),
        product_id: formData.get("product_id"),
        price: parseFloat(formData.get("price") as string),
        freight_value: parseFloat(formData.get("freight_value") as string)
    };

    const apiUrl = process.env.INTERNAL_API_URL || "http://app:8080";
    try {
        const res = await fetch(`${apiUrl}/ventas`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(payload),
        });
        
        if (!res.ok) {
            const errText = await res.text();
            return { error: errText };
        }
        return await res.json();
    } catch (e) { 
        return { error: "Error de conexión con PostgreSQL" }; 
    }
};

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const url = new URL(request.url);
  const p = url.searchParams;
  const fecha = p.get("inicio") || ""; 
  const apiUrl = process.env.INTERNAL_API_URL || "http://app:8080";
  
  try {
    const [hRes, eRes, vRes, sRes, optRes, catRes] = await Promise.all([
      fetch(`${apiUrl}/health`),
      fetch(`${apiUrl}/ventas/por-estado?inicio=${fecha}`),
      fetch(`${apiUrl}/ventas?limit=10&${p.toString()}`),
      fetch(`${apiUrl}/dashboard/stats?inicio=${fecha}`),
      fetch(`${apiUrl}/ventas/opciones-post`), 
      fetch(`${apiUrl}/categorias`), // Traemos las categorías para el select
    ]);

    const stats = await sRes.json();
    const ventasPorEstado = await eRes.json();

    return {
      health: await hRes.json().catch(() => ({ status: 'error' })),
      ventasPorEstado: Array.isArray(ventasPorEstado) ? ventasPorEstado : [],
      ventasRecientes: await vRes.json().catch(() => []),
      opcionesPost: await optRes.json().catch(() => ({})),
      categorias: await catRes.json().catch(() => []),
      stats: stats || { ventas_dia: 0, ticket_promedio: 0, top_categoria: 'N/A', variacion: 0 },
      filters: { inicio: fecha, cliente: p.get("cliente") || "", estado: p.get("estado") || "", categoria: p.get("categoria") || "" }
    };
  } catch (e) {
    return { error: true, ventasPorEstado: [], ventasRecientes: [], categorias: [], stats: { ventas_dia: 0, ticket_promedio: 0, top_categoria: 'N/A', variacion: 0 } };
  }
};

export default function Index() {
  const data: any = useLoaderData();
  const actionData: any = useActionData();
  const [params, setSearchParams] = useSearchParams();
  const navigation = useNavigation();
  const navigate = useNavigate();
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [selectedOrder, setSelectedOrder] = useState<any>(null);
  const isLoading = navigation.state === "loading";

  useEffect(() => {
    if (actionData?.status === "created") {
        alert("¡Venta insertada correctamente en DB!\nOrder ID: " + actionData.order_id);
        setIsModalOpen(false);
    } else if (actionData?.error) {
        alert("Error de validación: \n" + actionData.error);
    }
  }, [actionData]);

  if (data.error) return <div className="p-20 text-center font-black text-red-500">BACKEND OFFLINE - REVISA DOCKER LOGS</div>;

  return (
    <div className="min-h-screen bg-[#F1F5F9] text-slate-900 p-4 md:p-8 font-sans">
      
      {/* HEADER */}
      <header className="flex justify-between items-center mb-8">
        <div>
            <h1 className="text-3xl font-black tracking-tighter italic">VALDEZ<span className="text-blue-600">.DATA</span></h1>
            <p className="text-[10px] font-bold text-slate-400 uppercase tracking-widest">Real-time Analytics Engine</p>
        </div>
        <button onClick={() => setIsModalOpen(true)} className="bg-blue-600 cursor-pointer text-white px-6 py-3 rounded-2xl font-black text-[11px] uppercase tracking-widest hover:bg-black transition-all shadow-lg flex items-center gap-2">
            <Plus size={16}/> Crear Venta
        </button>
      </header>

      {/* 1. KPI CARDS */}
      <section className="grid grid-cols-1 gap-4 mb-8 md:grid-cols-4">
        <KpiCard title={data.filters?.inicio ? `Ventas (${data.filters.inicio})` : "Ventas Globales"} value={`$${data.stats.ventas_dia.toLocaleString()}`} icon={<ShoppingBag size={20}/>} />
        <KpiCard title="Ticket Promedio" value={`$${data.stats.ticket_promedio.toFixed(2)}`} icon={<Activity size={20}/>} />
        <KpiCard title="Top Categoría" value={data.stats.top_categoria.split('_').join(' ')} icon={<Package size={20}/>} />
        <KpiCard 
            title={data.filters?.inicio ? "Variación vs Ayer" : "Variación (ND)"} 
            value={data.filters?.inicio ? `${data.stats.variacion.toFixed(1)}%` : "-"} 
            icon={data.stats.variacion >= 0 ? <TrendingUp size={20}/> : <TrendingDown size={20}/>} 
            isTrend={!!data.filters?.inicio}
            trendValue={data.stats.variacion}
        />
      </section>

      {/* 2. GRÁFICA FULL-WIDTH */}
      <section className="bg-white p-8 rounded-[3rem] shadow-sm border border-slate-200 mb-8 overflow-hidden relative">
        <h2 className="text-[11px] font-black text-slate-400 uppercase tracking-[0.3em] mb-8">Distribución por Sucursal (Ingresos)</h2>
        <div className="h-[320px] w-full">
            {isLoading ? (
                <div className="w-full h-full bg-slate-50 rounded-[2.5rem] animate-pulse flex items-center justify-center text-slate-300 font-black italic text-xl uppercase">Analizando Datos...</div>
            ) : (
                <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={data.ventasPorEstado}>
                        <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#F1F5F9" />
                        <XAxis dataKey="estado" axisLine={false} tickLine={false} fontSize={12} fontWeight={800} />
                        <Tooltip cursor={{fill: '#F8FAFC'}} contentStyle={{borderRadius: '24px', border: 'none', boxShadow: '0 20px 25px -5px rgb(0 0 0 / 0.1)'}} />
                        <Bar dataKey="monto_total" radius={[12, 12, 12, 12]} barSize={60}>
                            {data.ventasPorEstado.map((_: any, i: number) => (
                                <Cell key={i} fill={i === 0 ? '#2563EB' : '#E2E8F0'} />
                            ))}
                        </Bar>
                    </BarChart>
                </ResponsiveContainer>
            )}
        </div>
      </section>

      {/* 3. FILTROS Y TABLA */}
      <section className="bg-white rounded-[3rem] shadow-sm border border-slate-200 overflow-hidden">
        <div className="p-8 border-b border-slate-50 bg-slate-50/50">
            <Form className="flex flex-wrap gap-4 items-center">
                <div className="flex items-center bg-white rounded-2xl px-4 py-3 border border-slate-200 flex-1 min-w-[200px] shadow-inner">
                    <Search size={18} className="text-slate-400 mr-2"/>
                    <input name="cliente" placeholder="ID Cliente único..." className="bg-transparent outline-none text-xs w-full font-bold" defaultValue={data.filters.cliente} />
                </div>
                
                {/* SELECT DE CATEGORÍAS */}
                <div className="flex items-center bg-white rounded-2xl px-4 py-3 border border-slate-200 min-w-[200px]">
                    <Package size={18} className="text-slate-400 mr-2"/>
                    <select name="categoria" className="bg-transparent outline-none text-xs w-full font-bold cursor-pointer" defaultValue={data.filters.categoria}>
                        <option value="">Categoría: Todas</option>
                        {data.categorias?.map((c: string) => (
                            <option key={c} value={c}>{c.replace(/_/g, ' ')}</option>
                        ))}
                    </select>
                </div>

                <select name="estado" className="bg-white rounded-2xl px-4 py-3 border border-slate-200 text-xs font-black outline-none cursor-pointer" defaultValue={data.filters.estado}>
                    <option value="">Sucursal: Todas</option>
                    <option value="SP">São Paulo</option><option value="RJ">Rio de Janeiro</option><option value="MG">Minas Gerais</option>
                </select>
                
                <div className="flex items-center bg-white rounded-2xl px-4 py-3 border border-slate-200">
                    <Calendar size={18} className="text-slate-400 mr-2"/>
                    <input type="date" name="inicio" className="bg-transparent text-xs font-black outline-none cursor-pointer" defaultValue={data.filters.inicio} />
                </div>
                
                <button type="submit" className="bg-slate-900 text-white px-8 py-3 rounded-2xl text-[10px] font-black uppercase tracking-widest hover:bg-black transition-all cursor-pointer">Filtrar</button>
                
                {/* BOTÓN LIMPIAR */}
                <button 
                    type="button" 
                    onClick={() => {
                        setSearchParams(new URLSearchParams());
                        navigate("/");
                    }} 
                    className="bg-red-50 cursor-pointer text-red-600 p-3 rounded-2xl hover:bg-red-100 transition-all tooltip relative group"
                >
                    <Eraser size={18}/>
                </button>
            </Form>
        </div>

        <div className="p-8">
            <div className="overflow-x-auto">
                <table className="w-full text-left">
                    <thead>
                        <tr className="text-[11px] font-black uppercase tracking-widest text-slate-400 border-b border-slate-100">
                            <th className="pb-5 px-2">Order ID</th>
                            <th className="pb-5">Customer ID</th>
                            <th className="pb-5 text-right">Acción</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-slate-50">
                        {isLoading ? <SkeletonRows /> : data.ventasRecientes.map((v: any) => (
                            <tr key={v.order_id} className="group hover:bg-slate-50/50 transition-colors">
                                <td className="py-5 px-2">
                                    <p className="text-[11px] font-mono text-blue-600 font-bold uppercase tracking-widest">#{v.order_id.slice(-12)}</p>
                                    <p className="text-[10px] font-black text-slate-300">{new Date(v.purchase_timestamp).toLocaleDateString()}</p>
                                </td>
                                <td className="py-5">
                                    <p className="text-xs font-bold text-slate-600 truncate max-w-[250px]">{v.customer_id}</p>
                                </td>
                                <td className="py-5 text-right">
                                    <button onClick={() => setSelectedOrder(v)} className="bg-slate-100 text-slate-900 px-5 py-2 rounded-xl text-[10px] font-black uppercase tracking-widest hover:bg-blue-600 hover:text-white transition-all cursor-pointer">Ver Detalle</button>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
                {data.ventasRecientes.length === 0 && !isLoading && (
                    <div className="py-10 text-center text-slate-400 font-bold text-sm">No se encontraron ventas con estos filtros.</div>
                )}
            </div>
            
            {/* PAGINACIÓN */}
            <div className="flex justify-between items-center mt-10 border-t border-slate-50 pt-8">
                <button onClick={() => { params.set("offset", (Math.max(0, parseInt(params.get("offset") || "0") - 10)).toString()); setSearchParams(params); }} className="p-4 bg-slate-100 rounded-2xl hover:bg-blue-600 hover:text-white transition-all shadow-sm cursor-pointer"><ChevronLeft size={24}/></button>
                <button onClick={() => { params.set("offset", (parseInt(params.get("offset") || "0") + 10).toString()); setSearchParams(params); }} className="p-4 bg-slate-100 rounded-2xl hover:bg-blue-600 hover:text-white transition-all shadow-sm cursor-pointer"><ChevronRight size={24}/></button>
            </div>
        </div>
      </section>

      {/* MODAL CREAR VENTA */}
      {isModalOpen && (
        <div className="fixed inset-0 bg-slate-900/80 backdrop-blur-xl flex items-center justify-center p-6 z-[60]">
            <Form method="post" onSubmit={() => setIsModalOpen(false)} className="bg-white rounded-[4rem] p-12 max-w-lg w-full shadow-2xl relative border-t-[12px] border-blue-600">
                <h3 className="text-4xl font-black tracking-tighter mb-8 italic">Simulación de Venta</h3>
                <div className="space-y-4 text-left">
                    <FormInput label="Customer ID" name="customer_id" defaultValue={data.opcionesPost?.customer_id} />
                    <FormInput label="Seller ID" name="seller_id" defaultValue={data.opcionesPost?.seller_id} />
                    <FormInput label="Product ID" name="product_id" defaultValue={data.opcionesPost?.product_id} />
                    <div className="grid grid-cols-2 gap-4">
                        <FormInput label="Monto" name="price" defaultValue="149.90" />
                        <FormInput label="Flete" name="freight_value" defaultValue="18.20" />
                    </div>
                </div>
                <div className="mt-12 flex gap-4">
                    <button type="button" onClick={() => setIsModalOpen(false)} className="flex-1 py-5 font-black uppercase text-[11px] tracking-widest text-slate-400 cursor-pointer">Cancelar</button>
                    <button type="submit" className="flex-1 bg-slate-900 text-white py-5 rounded-3xl font-black uppercase text-[11px] tracking-widest hover:bg-blue-600 transition-all shadow-xl cursor-pointer">Confirmar Venta</button>
                </div>
            </Form>
        </div>
      )}

      {/* MODAL DETALLE */}
      {selectedOrder && (
        <div className="fixed inset-0 bg-slate-900/60 backdrop-blur-md flex items-center justify-center p-6 z-50">
            <div className="bg-white rounded-[4rem] p-12 max-w-md w-full shadow-2xl">
                <div className="flex justify-between items-start mb-10">
                    <h3 className="text-3xl font-black tracking-tighter italic">Detalle de Orden</h3>
                    <button onClick={() => setSelectedOrder(null)} className="p-2 bg-slate-50 rounded-full hover:bg-red-50 hover:text-red-500 cursor-pointer"><X size={24}/></button>
                </div>
                <div className="space-y-8 text-left">
                    <DetailItem label="Unique Customer ID" value={selectedOrder.customer_id} isMono />
                    <DetailItem label="Fecha de Registro" value={new Date(selectedOrder.purchase_timestamp).toLocaleString()} />
                    <DetailItem label="Sucursal Origen" value={selectedOrder.estado} />
                </div>
                <button onClick={() => setSelectedOrder(null)} className="w-full mt-10 bg-slate-900 text-white py-5 rounded-3xl font-black uppercase text-[11px] tracking-widest hover:bg-blue-600 transition-all cursor-pointer">Cerrar</button>
            </div>
        </div>
      )}
    </div>
  );
}

function KpiCard({ title, value, icon, trendValue, isTrend }: any) {
  return (
    <div className="bg-white p-8 rounded-[2.5rem] shadow-sm border border-slate-200 group hover:shadow-xl transition-all">
      <div className="flex justify-between items-start mb-6">
        <div className="p-3 bg-slate-50 rounded-2xl text-slate-900 group-hover:bg-blue-50 group-hover:text-blue-600 transition-colors">{icon}</div>
        {isTrend && (
            <span className={`text-[10px] font-black px-3 py-1 rounded-full ${trendValue >= 0 ? 'bg-green-50 text-green-600' : 'bg-red-50 text-red-600'}`}>
                {trendValue >= 0 ? '+' : ''}{trendValue?.toFixed(1)}%
            </span>
        )}
      </div>
      <p className="text-[10px] font-black text-slate-400 uppercase tracking-widest mb-1 text-left">{title}</p>
      <p className="text-2xl font-black tracking-tighter truncate text-left">{value}</p>
    </div>
  );
}

function FormInput({ label, name, defaultValue }: any) {
    return (
        <div className="flex flex-col gap-2">
            <label className="text-[10px] font-black text-slate-400 uppercase tracking-widest ml-2">{label}</label>
            <input name={name} defaultValue={defaultValue} className="bg-slate-50 border border-slate-100 rounded-2xl px-5 py-4 text-xs font-bold outline-none shadow-inner" />
        </div>
    )
}

function DetailItem({ label, value, isMono }: any) {
    return (
        <div>
            <p className="text-[10px] font-black text-slate-400 uppercase tracking-[0.2em] mb-2">{label}</p>
            <p className={`text-sm font-bold text-slate-800 ${isMono ? 'font-mono text-[10px] break-all border-l-2 border-blue-600 pl-3' : ''}`}>{value}</p>
        </div>
    )
}

function SkeletonRows() {
    return <>{[1,2,3,4,5].map(i => <tr key={i}><td colSpan={3} className="py-6"><div className="h-12 bg-slate-50 rounded-[1.5rem] animate-pulse" /></td></tr>)}</>
}