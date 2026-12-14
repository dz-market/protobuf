package main

import (
	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"github.com/dz-market/protobuf/internal/registrygen"
)

func main() {
	protogen.Options{}.Run(
		func(gen *protogen.Plugin) error {
			gen.SupportedFeatures = uint64(
				pluginpb.CodeGeneratorResponse_FEATURE_SUPPORTS_EDITIONS,
			)

			gen.SupportedEditionsMaximum = descriptorpb.Edition_EDITION_2024
			gen.SupportedEditionsMinimum = descriptorpb.Edition_EDITION_2023

			return registrygen.Generate(gen)
		},
	)
}
