<?php
namespace PaddedLists;
/** @return array{string, string|null} */
function parts(string $x): array { [$name, $rest] = array_pad(explode(':', $x, 2), 2, null); return [$name, $rest]; }
function name(string $x): string { return array_pad(explode(':', $x), 3, null)[0]; }
function third(string $x): ?string { return array_pad(explode(':', $x), 3, null)[2]; }
/** @param list<string> $xs
 * @return array{string, string} */
function filled(array $xs): array { $xs = array_pad($xs, 2, ''); return [$xs[0], $xs[1]]; }

function before(string $x): string { return array_pad(explode(':', $x, 2), -2, null)[0]; }
function after(string $x): ?string { return array_pad(explode(':', $x, 2), -2, null)[1]; }
function second(string $x): string { return array_pad(explode(':', $x, 2), 2, null)[1]; }
function beyond(string $x): ?string { return array_pad(explode(':', $x), 2, null)[2]; }
/** @param list<string> $xs */
function first(array $xs): string { return array_pad($xs, 2, null)[0]; }
/** @param array<string, int> $xs */
function keyed(array $xs): int { return array_pad($xs, 2, 0)[1]; }
foreach (['parts', 'name', 'third', 'after', 'before', 'second'] as $f) {
    try { echo $f, ' ', json_encode((__NAMESPACE__ . "\\$f")('a')), "\n"; } catch (\TypeError $e) { echo $e->getMessage(), "\n"; }
}
echo @json_encode([beyond('a'), filled(['a']), keyed(['a' => 1])]), "\n";
