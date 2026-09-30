/*
MIT License

Copyright (c) 2026 Bruno Guimarães <brunoguimaraes.guigui@gmail.com>

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
*/
package cmd

import (
	_ "net/http/pprof"
	"os"

	"github.com/brunoguimas/lambda.git/internal/app"
	"github.com/brunoguimas/lambda.git/internal/core"
	"github.com/spf13/cobra"
)

var flags = core.Flags{}

var rootCmd = &cobra.Command{
	Use:   "lambda [flags] [file...]",
	Short: "Lambda is a minimalist vim inspired text editor written in go.",
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.Run(args, flags)
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&flags.Readonly, "readonly", "R", false, "open file in read-only mode")
}
