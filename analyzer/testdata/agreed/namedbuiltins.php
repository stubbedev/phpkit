<?php
namespace Agreed\Namedbuiltins;
/** @param list<int> $l */
function f(string $s, array $l): void {
    \Agreed\shown(explode(string: 'a,b', separator: ','));
    \Agreed\shown(explode(separator: ',', string: 'a,b'));
    \Agreed\shown(explode(',', limit: 1, string: 'a,b'));
    \Agreed\shown(implode(array: ['a', 'b'], separator: ','));
    \Agreed\shown(range(end: 3, start: 1));
    \Agreed\shown(array_slice(offset: 1, array: ['a', 'b']));
    \Agreed\shown(array_map(array: $l, callback: fn (int $i): string => (string) $i));
    \Agreed\shown(array_filter($l, mode: ARRAY_FILTER_USE_KEY, callback: fn (int $k): bool => $k > 1));
    \Agreed\shown(count(value: $l));
}
