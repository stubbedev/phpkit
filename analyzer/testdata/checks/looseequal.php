<?php

namespace Checks\LooseEqual;

function literals(): void
{
    if (1 == '1') {
        echo 'a';
    }
    if ('abc' == 0) {
        echo 'b';
    }
    if (null == false) {
        echo 'c';
    }
    if ('1e1' == '10') {
        echo 'd';
    }
    if (true != 'x') {
        echo 'e';
    }
    if ('abc' == null) {
        echo 'f';
    }
}

function notANumber(float $f): void
{
    if (NAN == NAN) {
        echo 'a';
    }
    if ($f != NAN) {
        echo 'b';
    }
}

function declared(int $i, string $s, float $f, ?int $n, bool $b): void
{
    if ($i == 'abc') {
        echo 'a';
    }
    if ($s == []) {
        echo 'b';
    }
    if ($f == [1]) {
        echo 'c';
    }
    if ($i == '1') {
        echo 'd';
    }
    if ($n == null) {
        echo 'e';
    }
    if ($b == 'abc') {
        echo 'f';
    }
    if ($s == 0) {
        echo 'g';
    }
    if ($i == 'abc' || $s == 'x') {
        echo 'h';
    }
}
