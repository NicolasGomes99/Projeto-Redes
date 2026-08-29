# 🚀 Argos Net Mapper

![Banner do Projeto](https://cdn.dribbble.com/userupload/42462891/file/original-2f612076f7073b798d9b17f647e8d0f2.gif)

O **Argos Net Mapper** é um scanner e mapeador de redes ativo e passivo, desenvolvido em **Golang** para a disciplina de Redes de Computadores (2026.1). Ele une varreduras nas camadas de Enlace (L2) e Rede/Transporte (L3/L4) acessando diretamente a placa de rede em nível de Kernel (através da `libpcap`). O projeto é extremamente veloz graças ao multithreading nativo da linguagem e possui banco de dados local embarcado (**SQLite3**).

---

## ✨ Principais Recursos e Aprimoramentos

* ⚡ **Descoberta Híbrida L2/L3:** Combina o protocolo ARP (para descoberta em camada de enlace, na mesma sub-rede) com ICMP Ping (na camada de rede, cruzando roteadores) para uma visão completa do ambiente de rede.
* 🔎 **Port Scanner Paralelizado:** Identifica se as 25 portas TCP mais utilizadas (80, 443, 22, 3389, etc) estão abertas. O motor dispara *goroutines* concorrentes controladas por um Semáforo global (`dialSemaphore`) para evitar sobrecargas de SO (*too many open files*).
* 🧠 **Enriquecimento de Dados Profundo:** Transforma informações cruas (MAC/IP) em dados úteis:
  * Resolução de fabricantes de placas de rede via Parser OUI (banco oficial da Wireshark).
  * Descoberta de serviços e nomes de Smart TVs e impressoras locais (UPnP e mDNS/Bonjour).
  * Captura da Tag HTML `<title>` das aplicações rodando na porta 80 HTTP.
* 🕵️‍♂️ **Passive OS Fingerprinting (Identificação Furtiva de SO):** Analisa passivamente o cabeçalho IPv4 dos pacotes retornados (como ICMP Echo Reply). Analisando o `Time-To-Live (TTL)` da resposta, injeta na tela se o dispositivo é Linux/Unix, Windows ou um Equipamento de Rede Nativo (Roteadores Cisco, etc).
* 👻 **Modo Sniffer Passivo (`-passive`):** Transforma o sistema em um fantasma na rede. Silencia qualquer emissão de tráfego ativo e passa apenas a escutar e dissecar pacotes em transição (Broadcasts, ARP replies) — ideal para auditorias em redes rígidas com firewalls.
* 🌐 **Web Dashboard Interativo (`-web 8080`):** Habilita uma API REST estritamente nativa (`/api/devices`) em conjunto com uma Interface gráfica Dark Theme (HTML/Tailwind CSS) servida no próprio binário via chamadas assíncronas (Fetch API).
* 🧪 **Qualidade e Resiliência:** Código estruturado, Mocks nativos de Rede (HTTP Falso/SQLite em Memória) e testes unitários de regras de negócio.

---

## 🚀 Como Baixar e Executar

A compilação do projeto cria um arquivo único estático (sem depender de runtimes instalados). Baixe o binário para o seu Sistema Operacional acessando as **[Releases](#)** do Github.

### 🐧 Executando no Linux / macOS

No Linux e no macOS, as bibliotecas do `libpcap` normalmente já são nativas, exigindo apenas elevação de privilégios.

1. Baixe o executável respectivo (`argos-net-mapper-linux-amd64` ou `argos-net-mapper-darwin-arm64`).
2. Dê permissão de execução:
   ```bash
   chmod +x argos-net-mapper-linux-amd64
   ```
3. Execute-o como superusuário para ter acesso raw aos sockets de rede:
   ```bash
   sudo ./argos-net-mapper-linux-amd64
   ```

### 🪟 Executando no Windows 11 (Npcap)

Para executar no Windows, é **estritamente necessário** instalar o driver **Npcap** para permitir a interceptação direta de pacotes em kernel-level.

1. **Instalação do Driver:**
   * Baixe a versão testada e homologada: **[Npcap v1.88 (npcap-1.88.exe)](https://npcap.com/dist/npcap-1.88.exe)**.
   * Prossiga com a instalação "padrão" (Não é necessário marcar opções como "Restrict to Administrators only").
2. **Execução:**
   * Certifique-se de que não haja outros softwares de captura (como o Wireshark) bloqueando agressivamente a placa.
   * Clique com o **botão direito** no executável baixado (`argos-net-mapper-windows-amd64.exe`) e selecione **"Executar como Administrador"**.
   * Em caso de falha de interface, a tela vermelha aguardará 30 segundos no console antes de fechar, para exibir claramente a causa do problema.

---

## 🛠 Comandos de Execução da Ferramenta

Após aberto como Superusuário/Administrador, o Argos suporta Flags customizadas via linha de comando:

* **Início Padrão (Scanner Ativo via ARP/ICMP):**
  ```bash
  sudo ./argos-net-mapper
  ```
* **Modo Passivo (Apenas escuta invisível):**
  ```bash
  sudo ./argos-net-mapper -passive
  ```
* **Habilitar Dashboard na Web (Porta 8080):**
  ```bash
  sudo ./argos-net-mapper -web 8080
  ```
  Acesse `http://localhost:8080` no navegador.

---

## 🧑‍💻 Compilação Cruzada (Cross-Compilation Build)

Como o projeto utiliza **CGO** obrigatório (pela dependência de `gopacket/pcap` e `go-sqlite3`), não basta rodar apenas `GOOS=windows go build`. A compilação cruzada exige toolchains em C específicas para os sistemas-alvo.

### Usando Make
Se você deseja gerar do zero todos os binários para Mac, Linux e Windows 100% autônomos, utilize nossa esteira pronta que faz uso do **Docker** (com containers `argos-zig-builder` e `argos-cross-builder`):

```bash
# Isso inicializa imagens locais e compila o código para 4 plataformas (amd64/arm64) via xgo e zig cc
make build-all
```

Ao finalizar, todos os arquivos hash (SHA256) e executáveis estarão na pasta `/dist/`.

---
*Projeto da disciplina de Redes de Computadores.*
