<?php

namespace EndingIncludes;

function closed(): void
{
    require __DIR__ . '/maintenance.php';
    echo 'after a file that exits';
}

function thrown(): int
{
    try {
        include __DIR__ . '/throwing.php';
        echo 'after a file that throws';
    } catch (\LogicException) {
        echo 'caught';
    }

    return 1;
}

function atLast(): void
{
    try {
        include __DIR__ . '/throwing.php';
    } finally {
        echo 'however it ends';
    }
    echo 'after the finally';
}

function throughAnother(): void
{
    include __DIR__ . '/nested.php';
    echo 'after a file that includes one that exits';
}

function maybeClosed(bool $closed): void
{
    if ($closed) {
        require __DIR__ . '/maintenance.php';
        echo 'after it in the branch';
    }
    echo 'where it is not included';
}

function eitherWay(bool $closed): void
{
    if ($closed) {
        require __DIR__ . '/maintenance.php';
    } else {
        return;
    }
    echo 'after both';
}

function once(): void
{
    require_once __DIR__ . '/maintenance.php';
    echo 'where it was included before';
}

function sometimes(): void
{
    include __DIR__ . '/sometimes.php';
    echo 'where the file returns';
}

function made(): \Closure
{
    return function (): void {
        require __DIR__ . '/maintenance.php';
        echo 'after it in the closure';
    };
}

function looped(array $files): void
{
    foreach ($files as $file) {
        if ($file === 'last') {
            require __DIR__ . '/maintenance.php';
        }
        echo $file;
    }
    echo 'after the loop';
}
