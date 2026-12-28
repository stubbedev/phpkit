<?php

namespace Undeclared\ReferencesReplaced;

function thenLooped()
{
    $list = [];
    $item = &$list['made'];
    $item = &$other;
    foreach ($list as &$each) {
        $seen = $each;
        $each = 1;
    }
    $left = $list;

    return $left;
}

function thenJoined(bool $write)
{
    $list = [];
    $item = &$list['made'];
    $item = &$other;
    if ($write) {
        $item = 1;
    }
    $left = $list;
    $right = $other;

    return [$left, $right];
}
