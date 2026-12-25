<?php
namespace Loose\Keyedlists;
/** @param list<mixed> $l
 * @param array<int, mixed> $i
 * @param non-empty-list<mixed> $n
 * @param list<int> $k
 * @param list<int|string> $q */
function b(array $l, array $i, $n, $k, $q): void { st($l); st($i); st($n); st($k); st($q); ss($l); ss($k); }
/** @param array<string, mixed> $p */ function st(array $p): void { echo count($p); }
/** @param array<string, string> $p */ function ss(array $p): void { echo count($p); }
