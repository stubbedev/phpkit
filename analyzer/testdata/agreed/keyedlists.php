<?php
namespace Agreed\Keyedlists;
/** @param list<mixed> $l
 * @param array<int, mixed> $i
 * @param non-empty-list<mixed> $n */
function b(array $l, $i, $n, array $raw, $u): void { st($l); sq($l); st($n); st($raw); st(array_values($raw)); st(array_values($u)); st(array_keys($raw)); st(func_get_args()); sn($l); st([]); st(explode(',', 'a')); si($l); if ($l === []) { st($l); } st(array_filter($l)); }
/** @param array<string, mixed> $p */ function st(array $p): void { echo count($p); }
/** @param array<string, int> $p */ function sq(array $p): void { echo count($p); }
/** @param array<non-empty-string, mixed> $p */ function sn(array $p): void { echo count($p); }
/** @param array<int<1, max>, mixed> $p */ function si(array $p): void { echo count($p); }
/** @return array<string, mixed> */ function r(array $raw): array { return array_values($raw); }
class P { /** @var array<string, mixed> */ private array $p = []; public function s(array $raw): void { $this->p = array_values($raw); echo count($this->p); } }
