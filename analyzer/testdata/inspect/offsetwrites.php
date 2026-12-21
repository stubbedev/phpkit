<?php
namespace Inspect\OffsetWrites;
class Obj {}
/** @param \ArrayAccess<int, string>|array<int, string> $aaa
 * @param array<string, string|list<string>> $q
 * @param string|list<string> $ls
 * @param \ArrayAccess<int, string>|array{a: array<string>} $s */
function f($aaa, $q, $ls, string $k, ?string $ns, string|\ArrayObject $sa, $s, int|string $is): void {
    $x = $aaa;
    $x['x'] = 'x';
    show($x);
    $x = $aaa;
    $x[1] = 5;
    show($x);
    $x = $aaa;
    $x[$is] = 'x';
    show($x);
    $x = $q;
    $x[$k][] = 'x';
    show($x, $x[$k]);
    $x = $ls;
    $x[] = 'x';
    show($x);
    $x = $ls;
    $x['a'] = 'x';
    show($x);
    $x = $ls;
    $x[1] = 'x';
    show($x);
    $x = $ns;
    $x['a'] = 'x';
    show($x);
    $x = $sa;
    $x['a'] = 'x';
    show($x);
    $x = $s;
    $x['a'][] = 'x';
    show($x);
    $x = $k;
    $x[] = 'x';
    show($x);
}
function show(mixed ...$values): void { var_dump($values); }
