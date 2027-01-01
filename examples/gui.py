"""Небольшой клиент Doctor с локальным транспортом MCP. Нужны Python 3 и Tk."""
import json
import queue
import subprocess
import sys
import threading
import tkinter as tk
from tkinter import ttk


def read(app, target):
    proc = subprocess.Popen([app, "service"], stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                            text=True, encoding="utf-8")

    def send(number, method, params):
        msg = dict(jsonrpc="2.0", method=method, params=params)
        if number:
            msg["id"] = number
        proc.stdin.write(json.dumps(msg) + "\n")
        proc.stdin.flush()
        if number:
            while line := proc.stdout.readline():
                answer = json.loads(line)
                if answer.get("id") == number:
                    return answer["result"]
            raise RuntimeError("Doctor завершил сеанс")

    try:
        send(1, "initialize", dict(protocolVersion="2025-06-18", capabilities={},
                                   clientInfo={"name": "doctor-gui", "version": "1"}))
        send(None, "notifications/initialized", {})
        result = send(2, "tools/call", dict(name="doctor_check", arguments={"target": target}))
        return result["structuredContent"]["results"]
    finally:
        proc.stdin.close()
        try:
            proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()


def main(app, target):
    root = tk.Tk()
    root.title("Doctor")
    root.geometry("860x420")
    result = queue.Queue()
    table = ttk.Treeview(root, columns=("status", "name", "message"), show="headings")
    for key, title, width in [("status", "Статус", 90), ("name", "Проверка", 240),
                              ("message", "Результат", 510)]:
        table.heading(key, text=title)
        table.column(key, width=width)
    table.pack(fill="both", expand=True)

    def update():
        try:
            result.put(read(app, target))
        except Exception as error:
            result.put([dict(status="ERROR", name="Doctor", message=str(error))])

    def display():
        if result.empty():
            root.after(100, display)
            return
        table.delete(*table.get_children())
        for row in result.get():
            table.insert("", "end", values=(row["status"], row["name"], row["message"]))
        button.config(text="Обновить", state="normal")

    def refresh():
        button.config(text="Проверяю…", state="disabled")
        threading.Thread(target=update, daemon=True).start()
        display()

    button = ttk.Button(root, command=refresh)
    button.pack(pady=8)
    refresh()
    root.mainloop()


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else "doctor", sys.argv[2] if len(sys.argv) > 2 else "")
