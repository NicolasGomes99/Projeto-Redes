package web

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/nettojulio/argos-net-mapper/internal/db"
)

func StartServer(ctx context.Context, port string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", serveDashboard)
	mux.HandleFunc("/api/devices", serveAPI)

	addr := fmt.Sprintf(":%s", port)
	slog.Info("Web Dashboard rodando", "url", "http://localhost"+addr)

	server := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Erro no servidor Web", "erro", err)
		}
	}()

	<-ctx.Done()
	slog.Info("Encerrando Web Dashboard graciosamente...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func serveAPI(w http.ResponseWriter, r *http.Request) {
	devices := db.GetAllDevices()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(devices); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

const htmlTemplate = `<!DOCTYPE html>
<html lang="pt-br" class="dark">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Argos Net Mapper - Dashboard</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <style>
        body { background-color: #0f172a; color: #f8fafc; font-family: ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, "Noto Sans", sans-serif; }
    </style>
</head>
<body class="p-8">
    <div class="max-w-7xl mx-auto">
        <header class="mb-8 flex items-center justify-between border-b border-slate-700 pb-4">
            <div>
                <h1 class="text-3xl font-bold text-emerald-400">Argos Net Mapper</h1>
                <p class="text-slate-400 text-sm mt-1">Painel de Monitoramento de Rede em Tempo Real</p>
            </div>
            <div class="animate-pulse flex space-x-2 items-center">
                <div class="h-3 w-3 bg-emerald-500 rounded-full"></div>
                <span class="text-sm text-slate-300">Live (Auto-refresh)</span>
            </div>
        </header>

        <!-- Filtros -->
        <div class="mb-4 flex flex-wrap gap-4 bg-slate-800 p-4 rounded-xl border border-slate-700">
            <input type="text" id="filterIP" placeholder="🔍 Filtrar IP..." class="bg-slate-900 text-sm text-white px-3 py-2 rounded-md border border-slate-700 focus:outline-none focus:border-emerald-500 flex-1 min-w-[150px]" onkeyup="applyFilters()">
            <input type="text" id="filterMAC" placeholder="🔍 Filtrar MAC..." class="bg-slate-900 text-sm text-white px-3 py-2 rounded-md border border-slate-700 focus:outline-none focus:border-emerald-500 flex-1 min-w-[150px]" onkeyup="applyFilters()">
            <input type="text" id="filterHost" placeholder="🔍 Filtrar Host..." class="bg-slate-900 text-sm text-white px-3 py-2 rounded-md border border-slate-700 focus:outline-none focus:border-emerald-500 flex-1 min-w-[150px]" onkeyup="applyFilters()">
            <input type="text" id="filterVendor" placeholder="🔍 Filtrar Fabricante..." class="bg-slate-900 text-sm text-white px-3 py-2 rounded-md border border-slate-700 focus:outline-none focus:border-emerald-500 flex-1 min-w-[150px]" onkeyup="applyFilters()">
        </div>

        <div class="bg-slate-800 rounded-xl shadow-lg border border-slate-700 overflow-hidden">
            <div class="overflow-x-auto">
                <table class="w-full text-left text-sm whitespace-nowrap">
                    <thead class="uppercase tracking-wider border-b-2 border-slate-700 bg-slate-900/50 text-slate-400 select-none">
                        <tr>
                            <th scope="col" class="px-6 py-4 cursor-pointer hover:text-emerald-400 transition-colors" onclick="sortBy('ip')">IP / MAC <span id="sort-ip" class="text-emerald-500"></span></th>
                            <th scope="col" class="px-6 py-4 cursor-pointer hover:text-emerald-400 transition-colors" onclick="sortBy('hostname')">Hostname / OS <span id="sort-hostname" class="text-emerald-500"></span></th>
                            <th scope="col" class="px-6 py-4 cursor-pointer hover:text-emerald-400 transition-colors" onclick="sortBy('vendor')">Fabricante <span id="sort-vendor" class="text-emerald-500"></span></th>
                            <th scope="col" class="px-6 py-4">Portas Abertas</th>
                            <th scope="col" class="px-6 py-4">Serviços Detectados</th>
                        </tr>
                    </thead>
                    <tbody id="table-body" class="divide-y divide-slate-700/50">
                        <!-- Renderizado via JS -->
                    </tbody>
                </table>
            </div>
        </div>
    </div>

    <script>
        let allDevices = [];
        let currentSortCol = 'ip';
        let currentSortAsc = true;

        async function fetchDevices() {
            try {
                const response = await fetch('/api/devices');
                const devices = await response.json();
                allDevices = devices || [];
                applyFilters();
            } catch (error) {
                console.error("Erro ao buscar devices:", error);
            }
        }

        function sortBy(col) {
            if (currentSortCol === col) {
                currentSortAsc = !currentSortAsc;
            } else {
                currentSortCol = col;
                currentSortAsc = true;
            }
            updateSortIcons();
            applyFilters();
        }

        function updateSortIcons() {
            document.querySelectorAll('th span').forEach(s => s.innerHTML = '');
            const icon = currentSortAsc ? '▲' : '▼';
            const span = document.getElementById('sort-' + currentSortCol);
            if(span) span.innerHTML = ' ' + icon;
        }

        function escapeHTML(str) {
            if (!str) return '-';
            return String(str)
                .replace(/&/g, "&amp;")
                .replace(/</g, "&lt;")
                .replace(/>/g, "&gt;")
                .replace(/"/g, "&quot;")
                .replace(/'/g, "&#039;");
        }

        function ipToNum(ip) {
            if (!ip) return 0;
            const parts = ip.split('.');
            if (parts.length !== 4) return 0;
            return parts.reduce((acc, octet) => (acc * 256) + parseInt(octet, 10), 0);
        }

        function applyFilters() {
            const fIP = document.getElementById('filterIP').value.toLowerCase();
            const fMAC = document.getElementById('filterMAC').value.toLowerCase();
            const fHost = document.getElementById('filterHost').value.toLowerCase();
            const fVendor = document.getElementById('filterVendor').value.toLowerCase();

            let filtered = allDevices.filter(d => {
                const ip = (d.ip || '').toLowerCase();
                const mac = (d.mac || '').toLowerCase();
                const host = (d.hostname || '').toLowerCase();
                const os = (d.os_fingerprint || '').toLowerCase();
                const vendor = (d.vendor || '').toLowerCase();
                
                if (fIP && !ip.includes(fIP)) return false;
                if (fMAC && !mac.includes(fMAC)) return false;
                if (fHost && !host.includes(fHost)) return false;
                if (fVendor && !vendor.includes(fVendor)) return false;
                return true;
            });

            filtered.sort((a, b) => {
                let valA = (a[currentSortCol] || '').toString().toLowerCase();
                let valB = (b[currentSortCol] || '').toString().toLowerCase();
                
                if (currentSortCol === 'ip') {
                    const numA = ipToNum(a.ip);
                    const numB = ipToNum(b.ip);
                    return currentSortAsc ? numA - numB : numB - numA;
                }

                if (valA < valB) return currentSortAsc ? -1 : 1;
                if (valA > valB) return currentSortAsc ? 1 : -1;
                return 0;
            });

            renderTable(filtered);
        }

        function renderTable(devices) {
            const tbody = document.getElementById('table-body');
            tbody.innerHTML = '';

            if (!devices || devices.length === 0) {
                tbody.innerHTML = '<tr><td colspan="5" class="px-6 py-8 text-center text-slate-500">Nenhum dispositivo encontrado...</td></tr>';
                return;
            }

            devices.forEach(d => {
                const tr = document.createElement('tr');
                tr.className = "hover:bg-slate-700/30 transition-colors";

                const osDisplay = d.os_fingerprint ? d.os_fingerprint : '<span class="text-slate-600">-</span>';
                
                let portsHtml = '<span class="text-slate-600">-</span>';
                if (d.portas_abertas && d.portas_abertas.length > 0) {
                    portsHtml = d.portas_abertas.map(p => '<span class="px-2 py-0.5 rounded-md bg-slate-700 text-slate-300 text-xs border border-slate-600">' + escapeHTML(p) + '</span>').join('');
                }

                let extraHtml = '<span class="text-slate-600">-</span>';
                if (d.info_extra && d.info_extra.length > 0) {
                    extraHtml = d.info_extra.map(i => '<span>' + escapeHTML(i) + '</span>').join('');
                }

                tr.innerHTML = 
                    '<td class="px-6 py-4">' +
                        '<div class="font-medium text-slate-200">' + escapeHTML(d.ip) + '</div>' +
                        '<div class="text-xs text-slate-500 font-mono mt-0.5">' + escapeHTML(d.mac) + '</div>' +
                    '</td>' +
                    '<td class="px-6 py-4">' +
                        '<div class="font-medium text-slate-300">' + escapeHTML(d.hostname) + '</div>' +
                        '<div class="text-xs text-emerald-400/80 mt-0.5">' + (d.os_fingerprint ? escapeHTML(d.os_fingerprint) : '<span class="text-slate-600">-</span>') + '</div>' +
                    '</td>' +
                    '<td class="px-6 py-4 text-slate-300">' +
                        escapeHTML(d.vendor) +
                    '</td>' +
                    '<td class="px-6 py-4">' +
                        '<div class="flex flex-wrap gap-1">' + portsHtml + '</div>' +
                    '</td>' +
                    '<td class="px-6 py-4">' +
                        '<div class="flex flex-col gap-1 max-w-xs truncate text-xs text-slate-400">' + extraHtml + '</div>' +
                    '</td>';
                tbody.appendChild(tr);
            });
        }

        // Init
        updateSortIcons();
        setInterval(fetchDevices, 5000);
        fetchDevices();
    </script>
</body>
</html>`

func serveDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprint(w, htmlTemplate)
}
