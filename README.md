# Indosat Info Service Simulation (*888*22#)

A simple Go-based simulation of Indosat’s USSD service (*888*22#) for the **Software Implementation and Testing** course.
This project demonstrates the connection between **DFD Level 1**, **PSPEC**, and the final code implementation for the "Check Quota" menu.

## Overview

The program simulates how Indosat’s USSD system works:

- User inputs the USSD code *888*22#.
- System displays a main menu.
- User selects the **Check Quota** option.
- System retrieves data from an in-memory data store and displays the quota information.

## Features

- Basic USSD simulation in Go
- Menu validation and error handling
- Implements PSPEC logic for "Check Quota"
- Uses simple in-memory data store (no database)

## How to Run

```bash
go run main.go
```

## Example Output

```
=== Sistem Layanan Info Indosat ===
Masukkan kode USSD (*888*22#): *888*22#
Menu Info & Bantuan:
1. IMPOIN
2. Cek Kuota
0. Keluar
Pilih menu: 2
Masukkan Nomor Pelanggan: 081234567890

=== HASIL INFORMASI KUOTA ===
Nomor Pelanggan : 081234567890
Sisa Kuota Utama : 5.50 GB
Berlaku sampai   : 31-10-2025
Status           : Aktif
```
