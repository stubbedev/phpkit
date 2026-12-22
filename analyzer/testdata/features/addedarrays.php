<?php
namespace Addedarrays;
use function PHPStan\dumpType;
/** @param array<int>|null $n
 * @param array<int> $l
 * @param array<int>|int $ia
 * @param array<int>|string $sa
 * @param array<int>|false $fa
 * @param array<int>|\stdClass $oa
 * @param iterable<int> $it */
function sums(mixed $a, ?array $n, array $l, ?int $i, $ia, $sa, $fa, $oa, $it, mixed $b): void {
    dumpType($l + $n);
    dumpType($n + $l);
    dumpType($l + $ia);
    dumpType($l + $sa);
    dumpType($l + $fa);
    dumpType($l + $oa);
    dumpType($l + $it);
    dumpType($fa + $fa);
    dumpType($l + $a);
    /** @phpstan-ignore binaryOp.invalid */
    $m = $a + $b;
    dumpType($m + $n);
    dumpType($m + $l);
    dumpType($m + $ia);
    dumpType($m + $sa);
    dumpType($m + $fa);
    dumpType($m + $oa);
    dumpType($n + $m);
    dumpType($m + $m);
    dumpType($m + $i);
    dumpType($m - $i);
    dumpType($m + null);
}
