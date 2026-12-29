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
var format string

var cmd = &cobra.Command{Use: "fakebr"}

var cnpjCmd = cobra.Command{
	Use: "cnpj",
	Run: func(cmd *cobra.Command, args []string) {
		alpha, _ := cmd.Flags().GetBool("alpha")
		output, _ := cmd.Flags().GetString("output")
		format, _ := cmd.Flags().GetString("format")

		cnpj := internal.GerarCNPJ(internal.CNPJConfig{Alpha: alpha})

		switch format {
		case "json":
			cnpj = internal.ToJsonFormat("cnpj", cnpj)
		case "xml":
			cnpj = internal.ToXmlFormat("cnpj", cnpj)
		}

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
		format, _ := cmd.Flags().GetString("format")

		cpf := internal.GerarCPF()

		switch format {
		case "json":
			cpf = internal.ToJsonFormat("cpf", cpf)
		case "xml":
			cpf = internal.ToXmlFormat("cpf", cpf)
		}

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
	Short:     "Gera uma inscricao estadual para a UF informada",
	ValidArgs: ufsValidas(),
	Args:      cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		output, _ := cmd.Flags().GetString("output")
		format, _ := cmd.Flags().GetString("format")

		uf := strings.ToUpper(args[0])
		if !internal.UFSuportada(uf) {
			return fmt.Errorf("uf invalida: %q (validas: %s)", args[0], strings.Join(internal.UFs, ", "))
		}

		ie := internal.GerarIE(uf)
		switch format {
		case "json":
			ie = internal.ToJsonFormat("ie", ie)
		case "xml":
			ie = internal.ToXmlFormat("ie", ie)
		}

		switch output {
		case "clipboard", "cp":
			if err := clipboard.WriteAll(ie); err != nil {
				fmt.Fprintln(os.Stderr, "erro ao copiar:", err)
			}
		default:
			fmt.Println(ie)
		}

		return nil
	},
}

// ufsValidas devolve as UFs aceitas pelo comando, em maiusculas e minusculas,
// para alimentar o autocomplete do cobra.
func ufsValidas() []string {
	validas := make([]string, 0, len(internal.UFs)*2)
	for _, uf := range internal.UFs {
		validas = append(validas, uf, strings.ToLower(uf))
	}

	return validas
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
	cmd.PersistentFlags().StringVarP(&format, "format", "f", "", "Changes format output")

	cnpjCmd.Flags().Bool("alpha", false, "Gera CNPJ no modelo alfanumérico")
	cmd.AddCommand(&cnpjCmd)
	cmd.AddCommand(&ieCmd)
	cmd.AddCommand(&cpfCmd)

	cmd.AddCommand(&apiCmd)
	cmd.AddCommand(&guiCmd)

	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
