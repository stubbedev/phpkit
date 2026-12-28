<?php

namespace Undeclared\KeysTested;

function byNothing()
{
    $list = [1, 2];
    $test = function () use (&$list) {
        if (empty($list[$missing])) {
            return false;
        }

        return true;
    };
    $empty = $test();

    return $empty;
}

function byParameter(int $at)
{
    $list = [1, 2];
    $test = function () use ($at, &$list) {
        if (empty($list[$at])) {
            return $at;
        }
        $key = $at;

        return $key;
    };
    $tested = $test();

    return $tested;
}
