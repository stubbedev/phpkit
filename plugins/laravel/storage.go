package laravel

import (
	"slices"
	"strings"

	"github.com/stubbedev/phpkit/analyzer"
	"github.com/stubbedev/phpkit/plugins/extension"
	"github.com/stubbedev/phpkit/types"
)

const (
	classDiskFactory = `Illuminate\Contracts\Filesystem\Factory`
	methodDisk       = "disk"
	methodDrive      = "drive"
	methodCloud      = "cloud"
)

func (r *resolver) storageReturns() []extension.Return {
	return []extension.Return{{On: slices.Concat(
		extension.Callees(classDiskFactory, methodDisk, methodDrive, methodCloud, methodBuild),
		extension.Callees(classStorageFacade, methodDisk, methodDrive, methodCloud, methodBuild),
	), Of: r.disk}}
}

// disk gives the class that the disks of every driver of the framework have.
func (r *resolver) disk(c analyzer.Call) (types.Type, bool) {
	if c.Returns.IsNil() || c.Returns.Kind() != types.KindNamed ||
		!strings.EqualFold(c.Returns.Class(), classFilesystem) && !strings.EqualFold(c.Returns.Class(), classCloud) {
		return types.Type{}, false
	}
	k, ok := r.cb.Class(classFilesystemAdapt)
	if !ok {
		return types.Type{}, false
	}
	return c.Arena.Named(k.Name(), types.Exact), true
}
