package convert

import (
	"github.com/HeyReyHR/app/internal/model"
)

// TODO: implement converters between ogen-generated API models and service models
// Example:
// func ToServiceExample(apiExample *ogen.Example) *model.Example {
//     if apiExample == nil {
//         return nil
//     }
//
//     return &model.Example{
//         ID:   apiExample.ID,
//         Name: apiExample.Name,
//     }
// }
//
// func ToAPIExample(serviceExample *model.Example) *ogen.Example {
//     if serviceExample == nil {
//         return nil
//     }
//
//     return &ogen.Example{
//         ID:   serviceExample.ID,
//         Name: serviceExample.Name,
//     }
// }

func placeholder(serviceExample *model.Example) *model.Example {
	return serviceExample
}
