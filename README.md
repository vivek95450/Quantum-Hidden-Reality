# 📘 📦 PROJECT: QUANTUM PLAYGROUND

## Complex Double-Slit & Bell Inequality Simulation (Go)

---

# 🧠 1. Overview

This project is a **Quantum Physics Playground** implemented in Go. It moves beyond simple trig functions into **Real Quantum Math** using complex wavefunctions and non-local entanglement.

👉 The simulation models:
1.  **Wave–Particle Duality**: Double-slit interference using complex amplitudes ($\psi \in \mathbb{C}$).
2.  **Entanglement & Non-Locality**: A simulation of the **Bell Test (CHSH Inequality)** to prove nature is non-local.

---

# 🎯 Goals

*   **Complex Math**: Use $e^{i\phi}$ for wave generation (Euler's form).
*   **Entanglement**: Generate correlated singlet-state pairs.
*   **Bell Test**: Prove $S > 2$ (CHSH violation), demonstrating that "spooky side-effects" are real.
*   **Data Export**: Export results to CSV for analysis (Python/Excel).

---

# 🏗️ 2. High-Level Design (HLD)

## 📊 System Architecture

```
                +----------------------+
                |   Input Parameters   |
                | (λ, angles, steps)   |
                +----------+-----------+
                           |
           +---------------+---------------+
           |                               |
           v                               v
 +----------------------+      +----------------------+
 |   Double-Slit Sim    |      |      Bell Test Sim   |
 |   (Wave-Particle)    |      |     (Entanglement)   |
 +----------+-----------+      +----------+-----------+
            |                             |
            v                             v
 +----------------------+      +----------------------+
 |    Export Engine     | <----+   Result Processor   |
 |  (CSV Serializer)    |      | (CHSH Correlation)   |
 +----------+-----------+      +----------------------+
            |
            v
 +----------------------+
 | Output (Histogram)   |
 +----------------------+
```

---

# ⚙️ 3. Low-Level Design (LLD)

## 📁 Modules

---

### 1. `wave.go`
**Responsibility:** Generate complex wave amplitude $\psi = e^{i\phi}$.

---

### 2. `interference.go`
**Responsibility:** Sum complex amplitudes from multiple slits. Includes your **Hidden Variable (λ)** hook.

---

### 3. `entanglement.go`
**Responsibility:** Generate entangled particle pairs (Spin Up/Down) in a singlet state.

---

### 4. `bell.go`
**Responsibility:** Run CHSH detections at specific detector angles and calculate the correlation value $S$.

---

### 5. `export.go`
**Responsibility:** Save interference data to `interference_data.csv`.

---

# 🧪 4. Experiments You Can Run

## ✅ 1. Standard Quantum Interference
```go
useHidden = false
```
👉 **Expected:** Clean, symmetrical interference pattern.

---

## ✅ 2. Bell Inequality Violation
Run `go run .` and observe the **CHSH Correlation Value (S)**.
*   If $S > 2$, local-realism is refuted (nature is quantum).
*   Quantum mechanics predicts $S \approx 2.82$ (Tsirelson's bound).

---

# 🚀 5. How to Run

1.  **Navigate to the directory:**
    ```bash
    cd double-slit
    ```

2.  **Run the simulation:**
    ```bash
    go run .
    ```

---

# 🧠 6. Why This Matters
This project sits at the intersection of **Physics, Simulation, and Reality Testing**. It doesn't just "show" patterns; it recreates the logic that makes quantum mechanics the most successful (and weirdest) theory in human history.

---

# 🧩 7. Feature Traceability

*   [x] Complex Wavefunctions
*   [x] Entanglement Simulation
*   [x] Bell Test (CHSH Violation)
*   [x] CSV Data Export
*   [ ] Future: Time-evolution Schrodinger simulation
