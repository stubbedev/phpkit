<?php

namespace Undeclared\AliasedByName;

function takesInt(int $n): void
{
}

function byName($x, $name)
{
    $r = &$$name;
    takesInt($x);
    $r = [];
    return is_array($x);
}

function extracted($x, array $all)
{
    extract($all, EXTR_REFS);
    takesInt($x);
    $all['x'] = [];
    return is_array($x);
}

function globals($x)
{
    $GLOBALS['made'] = &$x;
    takesInt($x);
    $GLOBALS['made'] = [];
    return is_array($x);
}

function itemOfName($x, $name)
{
    $all = [&$$name];
    takesInt($x);
    $all[0] = [];
    return is_array($x);
}

function evaluated($x)
{
    eval('$r = &$x;');
    takesInt($x);
    $r = [];
    return is_array($x);
}

$one = 1;
$all = ['x' => &$one];
var_dump(byName(1, 'x'), extracted(1, $all), globals(1), itemOfName(1, 'x'), evaluated(1));
