<?php

namespace Undeclared\MadeArrays;

function takesNullable(?\Countable $counted) {}

function assigned($x)
{
    trim($x);
    $x['a'] = 1;
    $written = $x;
    $isArray = is_array($x);
}

function appended($x)
{
    trim($x);
    $x['a']['b'][] = 1;
    $written = $x;
    $isArray = is_array($x);
}

function assignedOnNullable($x)
{
    takesNullable($x);
    $x['a'] = 1;
    $written = $x;
    $isArray = is_array($x);
}

function coalesced($x)
{
    trim($x);
    $x['a'] ??= 1;
    $isArray = is_array($x);
}

function destructured($x)
{
    trim($x);
    [$x['a']] = [1];
    $isArray = is_array($x);
}

function filledByCallee($x)
{
    trim($x);
    preg_match('/a/', 'a', $x['a']);
    $isArray = is_array($x);
}

function referred($x)
{
    trim($x);
    $r = &$x['a'];
    $isArray = is_array($x);
}

function found($x)
{
    if (is_string($x) || is_int($x)) {
        return;
    }
    if (false !== $at = array_search('1', $x)) {
        $item = $x[$at];
        $isInt = is_int($item);
    }
}

assigned(null);
appended(null);
assignedOnNullable(null);
coalesced(null);
destructured(null);
filledByCallee(null);
referred(null);
found([1]);
