<?php

namespace Mappedshapes;

final class Nothing
{
}

function show(Nothing $type): void
{
}

function a(string $u): void
{
    $p = parse_url($u);
    if ($p === false) {
        return;
    }
    $q = array_map('rawurldecode', $p);
    show($q);
    $r = array_map(rawurldecode(...), $p);
    show($r);
    $t = array_map(static fn ($x) => (string) $x, $p);
    show($t);
}

/** @param array<array<string>> $matches */
function b(array $matches): void
{
    $i = 0;
    $parts = [''];
    foreach ($matches as $match) {
        if (!$i && isset($match['separator'])) {
            $i = 1;
            $parts[1] = '';
        } else {
            show($parts);
            $parts[$i] .= $match[0];
        }
    }
    show($parts);
}
