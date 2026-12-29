package main

import (
	_ "embed"
	"fakebr/api"
	"fakebr/gui"
	"fakebr/internal"
	"fmt"
	"os"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
)

var output string

var cmd = &cobra.Command{Use: "fakebr"}

var cnpjCmd = cobra.Command{
	Use: "cnpj",
	Run: func(cmd *cobra.Command, args []string) {
		alpha, _ := cmd.Flags().GetBool("alpha")
		output, _ := cmd.Flags().GetString("output")

		cnpj := internal.GerarCNPJ(internal.CNPJConfig{Alpha: alpha})
		switch output {
		case "clipboard", "cp":
			if err := clipboard.WriteAll(cnpj); err != nil {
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

		cpf := internal.GerarCPF()
		switch output {
		case "clipboard", "cp":
			if err := clipboard.WriteAll(cpf); err != nil {
				fmt.Fprintln(os.Stderr, "erro ao copiar:", err)
			}
		default:
			fmt.Println(cpf)
		}
	},
}

var ieCmd = cobra.Command{
	Use:       "ie [uf]",
	ValidArgs: []string{"sp"},
	Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	Run: func(cmd *cobra.Command, args []string) {
		output, _ := cmd.Flags().GetString("output")
		uf := ""

		if len(args) == 1 {
			uf = strings.ToUpper(args[0])
		}

		ie := internal.GerarIE(uf)
		switch output {
		case "clipboard", "cp":
			if err := clipboard.WriteAll(ie); err != nil {
				fmt.Fprintln(os.Stderr, "erro ao copiar:", err)
			}
		default:
			fmt.Println(ie)
		}
	},
}

var apiCmd = cobra.Command{
	Use: "api",
	Run: func(cmd *cobra.Command, args []string) {
		api.RunServer()
	},
}

var guiCmd = cobra.Command{
	Use: "gui",
	Run: func(cmd *cobra.Command, args []string) {
		gui.StartWindow()
	},
}

func main() {
	cmd.PersistentFlags().StringVarP(&output, "output", "o", "", "Changes output mode")

	cnpjCmd.Flags().Bool("alpha", false, "Gera CNPJ no modelo alfanumérico")
	cmd.AddCommand(&cnpjCmd)
	cmd.AddCommand(&ieCmd)
	cmd.AddCommand(&cpfCmd)

	cmd.AddCommand(&apiCmd)
	cmd.AddCommand(&guiCmd)

	cmd.Execute()

}
