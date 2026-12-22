The subject's part, for computer networks, whose lessons are programs of the learner that speak a
protocol, run on hosts of a network made inside the course's container, and the captures of
their traffic the learner explains. The language of the lessons is Python 3.15.3 with pip, pytest
9.2.0, basedpyright 1.40.2 and Ruff 0.17.7, and scapy 2.8.0, which builds, sends, sniffs and
reads packets. The course's container has no network to install a package: a task runs with the
standard library — `socket`, `socketserver`, `asyncio`, `ssl`, `http`, `struct`, `ipaddress` —,
scapy, pytest and the kit's library netlab. Python's compiled modules and Ruff's cache go to a
folder of the container, and pytest keeps no cache, so the lesson's folder holds its sources and
what its programs write.
The container's own network is its loopback alone, where a lesson's server and client on
127.0.0.1 meet. A network of the lesson's own is made in a user namespace of the learner's uid,
which the course's container allows: there the uid is root of that network alone, with
interfaces, addresses, routes, bridges, `tc`, nftables, raw and packet sockets, captures and TUN
and TAP devices; nothing of it reaches the container's loopback, where the IDE lives, or the
machine's network. netlab, the kit's library, makes one from Python:
    from netlab import Lab

    with Lab() as lab:
        a, b, r = lab.host("a"), lab.host("b"), lab.host("r")
        lab.link(a, r, "10.0.1.2/24", "10.0.1.1/24")  # a's eth0 to r's eth0
        lab.link(b, r, "10.0.2.2/24", "10.0.2.1/24")  # b's eth0 to r's eth1
        a.ip("route", "add", "default", "via", "10.0.1.1")
        b.ip("route", "add", "default", "via", "10.0.2.1")
        r.netem("eth1", "delay", "30ms", "loss", "2%")
        server = b.popen(["python", "server.py", "10.0.2.2", "7000"])
        with r.capture("eth1", "trace.pcap", "tcp", "port", "7000"):
            print(a.run("python", "client.py", "10.0.2.2", "7000").stdout)
`lab.host(name)` is a network namespace with its loopback up; `lab.switch(name)` a host whose
bridge `br0` joins its links, the address given to its side going to `br0`; `lab.link(x, y,
address_x, address_y)` a veth pair, `eth0`, `eth1`… of each host in the order of its links, up,
with the addresses given. `host.run(*args)` runs a command on the host until it ends and gives
its `subprocess.CompletedProcess` with the output as text, raising on a failure unless
`check=False`; `host.popen(args)` starts a program that stays, which the lab ends; `host.ip(*args)`
runs `ip`; `host.netem(interface, *args)` sets tc's netem on what leaves an interface — `delay`,
`loss`, `duplicate`, `reorder`, `rate` —, and with no args removes it; `host.capture(interface,
path, *filter)` records by tcpdump into a pcap file while its `with` lasts; `host.command(args)`
is the command line that runs args on the host, for `asyncio.create_subprocess_exec`;
`host.shell()` opens bash on the host in the terminal. Its types are `Lab`, `Host`, `Switch` and
`Capture`, so a helper of a test takes `host: Host`. A lab closes at the end of its `with` or of
the program, ending its programs, its hosts and every process of its networks; a command of the
course's limit of time ends the processes of its group, and a daemon forks into a group of its own
and outlives it, so a server runs on a host in the foreground: dnsmasq by `--no-daemon` with
`--user=root`, as a lab gives it no group to change to, BIRD by `-f`, iperf3 by `-s` with no `-D`.
`netlab.available()` says whether the machine allows a user namespace: a machine whose AppArmor
keeps them from a container, as Ubuntu's may, refuses `Lab()` with `netlab.Refused`, and there a
lesson has the loopback alone; a test of a lab skips by `pytest.skip` when `available()` is false.
By hand, `unshare -Urn bash` in the IDE's terminal opens a shell as root of a network of its own,
in which `unshare -n sleep infinity &` holds a host more and
`nsenter -t PID -U -n --preserve-credentials ip …` acts on it; without `--preserve-credentials`
nsenter fails on `setgroups`. `ip netns` mounts, which the container does not allow.
In a lab, ping, arping, tracepath, traceroute, `mtr -r`, `ss`, `nc`, socat, curl, `dig @server`,
dnsmasq as the lesson's DNS server, openssl as a certificate authority and as a client or a
server of TLS, iperf3, `nmap -n` with its scans of connect and of SYN, BIRD 2 with `birdc -s`,
nftables and iptables with filter and NAT, conntrack and `ip tuntap` work, measured. A program on
a host runs as root of the lab, uid 0 there and the learner's uid outside: what it writes in the
lesson's folder is the learner's. tcpdump started there drops its rights to its own user, who has
no uid in the lab, and fails, unless `-Z root` keeps it root of the lab, as netlab gives it; with
`--immediate-mode` a packet reaches the file before tcpdump is stopped. tshark there says it runs
as root and goes on. The container's `/proc/sys` is read-only, in every network: a
sysctl is read there, and writing one fails; IPv4 forwards in each host as the learner's machine
forwards, on where Docker runs; IPv6 does not forward, so a host routes IPv4 alone; TCP's
congestion control is `cubic`, and a socket may choose `reno` by `TCP_CONGESTION`. The system's
resolver reads `/etc/hosts` alone, Docker's file, and asks no DNS: a name of the lesson resolves
by its own resolver, `dig @address`, or by the address itself, and a program on a host looks up
nothing for seconds.
The captures a lesson writes are its files, in its folder: the check hands in a capture by its
name and size, and the tutor reads it by `tshark -n -r trace.pcap`, its flags before `-r`:
`--display-filter=` such as `tcp.flags.syn==1`, `-V` for every field of a packet, `-x` for its
bytes, `-Tjson` for the whole tree; `tcpdump -n -r trace.pcap tcp port 7000` prints it in
tcpdump's words; `capinfos trace.pcap` gives its count and its time. A capture of TLS is read in
clear by a program that writes its keys — curl and Python's `ssl` with `SSLKEYLOGFILE=keys.log` —
and by tshark in the IDE's terminal with `-o tls.keylog_file:keys.log`, or termshark, its view
there. `openssl x509 -noout -text -in cert.pem` reads a certificate. scapy's `rdpcap` reads a
capture in a test; its fields are of no type, which basedpyright reports, so a test of scapy casts
them or a lesson's `pyproject.toml` softens `reportAny`.
`python -m pytest -q` runs a lesson's tests, and a test makes its lab in a fixture; `-k=expression`
or a path such as `test_echo.py::test_name` runs some of them, and `-s` shows what they print. A
flag that takes a value is given with `=`, as in `--tb=short`. `python lab.py` runs a lesson's
script, which may make a lab, run its programs and write a capture. `basedpyright .` checks the
types of the folder in its mode `recommended`, in which a warning fails it too: a result of a call
left unused is one, written `_ = …`. `ruff check --no-fix` and `ruff format --check` judge the code
as Ruff does in the IDE. The IDE has basedpyright, Ruff, debugpy and the tests of pytest in its
view of testing, which runs the tests of every lesson in one pytest: a name used by two lessons,
`test_step1.py` or `server.py`, fails the collection there or gives one lesson the other's module.
TCP's handshake and its closing, a window sliding as acknowledgements come, a lost segment sent
again after its timeout or three duplicate acknowledgements, the congestion window growing and
halving, a packet crossing routers with its TTL falling, ARP resolving before the first packet are
mechanisms better seen in motion, on a page of the lesson (`show_page`), than in one picture.
