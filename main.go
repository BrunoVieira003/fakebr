package main

import (
	"fakebr/internal"
	"fmt"
	"os"

	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
)

var output string

var cmd = &cobra.Command{Use: "fakebr"}

var cnpjCmd = cobra.Command{
	Use: "cnpj",
	Run: func(cmd *cobra.Command, args []string) {
		legacy, _ := cmd.Flags().GetBool("legacy")
		output, _ := cmd.Flags().GetString("output")

		cnpj := internal.GerarCNPJ(internal.CNPJConfig{Legacy: legacy})
		switch output {
		case "clipboard", "cp":
			if err := clipboard.WriteAll(cnpj); err != nil{
				fmt.Fprintln(os.Stderr, "erro ao copiar:", err)
			}
		default:
			fmt.Println(cnpj)
		}
	},
}

var cpfCmd = cobra.Command{
	Use: "cpf",
	Run: func(cmd *cobra.Command, args []string) {
		output, _ := cmd.Flags().GetString("output")

		cnpj := internal.GerarCPF()
		switch output {
		case "clipboard", "cp":
			if err := clipboard.WriteAll(cnpj); err != nil{
				fmt.Fprintln(os.Stderr, "erro ao copiar:", err)
			}
		default:
			fmt.Println(cnpj)
		}
	},
}

func main() {
	cmd.PersistentFlags().StringVarP(&output, "output", "o", "", "Changes output mode")

	cnpjCmd.Flags().Bool("legacy", false, "Gera CNPJ com modelo antigo")
	cmd.AddCommand(&cnpjCmd)
	cmd.AddCommand(&cpfCmd)

	cmd.Execute()

}
