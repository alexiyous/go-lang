package main

import "fmt"

type Payable interface {
	fmt.Stringer
	CalculatePay() float64
}

type SalariedEmployee struct {
	Name         string
	AnnualSalary float64
}

func (se SalariedEmployee) CalculatePay() float64 {
	return se.AnnualSalary / 12.0
}

func (se SalariedEmployee) String() string {
	return fmt.Sprintf("Salaried: %s (Annual: $%.2f)", se.Name, se.AnnualSalary)
}

type HourlyEmployee struct {
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (he HourlyEmployee) CalculatePay() float64 {
	return he.HourlyRate * he.HoursWorked
}

func (he HourlyEmployee) String() string {
	return fmt.Sprintf("Hourly: %s (Rate: $%.2f/hr, Hours %.1f)", he.Name, he.HourlyRate, he.HoursWorked)
}

type CommissionEmployee struct {
	Name           string
	BaseSalary     float64
	CommissionRate float64
	SalesAmount    float64
}

// String implements [fmt.Stringer].
func (c CommissionEmployee) String() string {
	return fmt.Sprintf("Commission: %s (Base: $%.2f, CommRate: %.2f%%, Sales: $%.2f)", c.Name, c.BaseSalary, c.CommissionRate*100, c.SalesAmount)
}

// CalculatePay implements [Payable].
func (c CommissionEmployee) CalculatePay() float64 {
	return c.BaseSalary + (c.CommissionRate * c.SalesAmount)
}

func PrintEmployeeSummary[P fmt.Stringer](employee P) {
	fmt.Printf(" - Processing: %s\n", employee)
}

func ProcessPayroll(employees []Payable) {
	fmt.Println("\n--- Processing Payroll ---")
	totalPayroll := 0.0
	for _, emp := range employees {
		PrintEmployeeSummary(emp)
		pay := emp.CalculatePay()
		fmt.Printf("    Monthly Pay: $%.2f\n", pay)
		totalPayroll += pay
	}

	fmt.Printf("\nTotal Monthly Payroll: $%.2f\n", totalPayroll)
	fmt.Printf("---------------------------")
}

func main() {
	fmt.Println("Payroll Processing System")

	salariedEmp := SalariedEmployee{Name: "Alice", AnnualSalary: 120000}
	hourlyEmp := HourlyEmployee{Name: "Bob", HourlyRate: 25.0, HoursWorked: 160}
	commissionEmp := CommissionEmployee{Name: "Charlie", BaseSalary: 3000, CommissionRate: 0.10, SalesAmount: 50000}

	payrollList := []Payable{salariedEmp, hourlyEmp, commissionEmp}
	ProcessPayroll(payrollList)
}
