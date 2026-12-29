<?php

namespace App\Arrays;

use function App\sink;

function items(string $key): void
{
    $all = ['a' => 'in a', 'b' => ['c' => 'in b c', 'd' => 'in b d'], 'in zero'];
    sink($all['a']);
    sink($all['b']['c']);
    sink($all[0]);
    $all['e']['f'] = 'in e f';
    sink($all['e']['f']);
    sink($all);
    sink($all[$key] ?? 'absent');
    $all[$key] = 'under any';
    sink($all['a']);
    $all[] = 'pushed';
    sink($all[1]);
    foreach ($all as $name => $each) {
        sink($name);
        sink($each);
    }
}

function taken(): void
{
    [0 => $first, 'k' => [$inner]] = ['one', 'k' => ['two']];
    sink($first);
    sink($inner);
    foreach ([['x' => 'three', 'y' => 'four']] as ['x' => $x]) {
        sink($x);
    }
    [$first, $inner] = [$inner, $first];
    sink($first);
}

function merged(): void
{
    $more = [...['spread'], 'after'];
    sink($more[0]);
    sink($more[1]);
    $sum = ['s' => 'left'] + ['t' => 'right'];
    sink($sum['t']);
    sink(array_merge($sum, ['u' => 'merged'])['u']);
    sink(implode(', ', ['joined one', 'joined two']));
    sink(array_reduce(['r1', 'r2'], fn(string $so, string $next) => $so . $next, 'start'));
    sink(array_filter(['kept', 'left out'], fn(string $each) => $each !== 'left out'));
    $sorted = ['z', 'y'];
    usort($sorted, function (string $one, string $other): int {
        sink($one);

        return strcmp($one, $other);
    });
    sink($sorted[0]);
}

function referred(): void
{
    $list = ['old one', 'old two'];
    foreach ($list as &$each) {
        $each .= 'changed';
    }
    unset($each);
    sink($list[1]);
    $slot = &$list['new'];
    $slot = 'through a slot';
    sink($list['new']);
    $kept = [&$other];
    $other = 'later';
    sink($kept[0]);
}

function deep(): void
{
    $deep = [];
    $deep['1']['2']['3']['4']['5']['6'] = 'at the bottom';
    $deep['1']['2']['3']['4']['5']['7'] = 'beside';
    sink($deep['1']['2']['3']['4']['5']['6']);
    $text = 'letters';
    sink($text[0]);
    $text[1] = 'x';
    sink($text);
}

items('a');
