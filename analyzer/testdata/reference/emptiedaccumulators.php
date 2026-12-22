<?php
namespace Emptiedaccumulators;
use function PHPStan\dumpType;
/** @param array<int> $xs */
function g(array $xs): void {
    $filled = [];
    foreach ($xs as $x) {
        dumpType($filled);
        $filled['k'] = $x;
        dumpType($filled);
        if (isset($filled['j'])) {
            dumpType($filled);
            $filled['j']++;
        } else {
            dumpType($filled);
            $filled['j'] = 0;
        }
        dumpType($filled);
    }
    dumpType($filled);
}
