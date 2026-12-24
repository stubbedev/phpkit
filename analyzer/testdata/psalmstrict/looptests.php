<?php

namespace LoopTests;

function wraps(?string $s, bool $b): void
{
    while (($s) && $b) {
        $b = random_int(0, 1) === 1;
    }
    while ($b && ($s)) {
        $b = random_int(0, 1) === 1;
    }
    while (($s && $b)) {
        $b = random_int(0, 1) === 1;
    }
    while ($b && ($s && $b)) {
        $b = random_int(0, 1) === 1;
    }
    do {
        $b = random_int(0, 1) === 1;
    } while (($s) && $b);
}

function alternatives(?string $s, bool $b): void
{
    while (($s) || $b) {
        $b = random_int(0, 1) === 1;
    }
}

function counted(?string $s): void
{
    for (; ($s) && random_int(0, 1) === 1;) {
        echo 1;
    }
}

function branches(?string $s): void
{
    if (($s) && random_int(0, 1) === 1) {
        echo 1;
    }
}

function nested(?string $s): void
{
    while (random_int(0, 1) === 1 && (($s) || random_int(0, 1) === 1)) {
        echo 1;
    }
}
