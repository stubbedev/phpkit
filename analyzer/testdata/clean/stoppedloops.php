<?php

declare(strict_types=1);

namespace StoppedLoops;

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function stopped(): void
{
    $go = true;
    $stop = function () use (&$go): void {
        $go = false;
    };
    while ($go) {
        $stop();
        show($go === true);
    }
}

function counted(): void
{
    $go = true;
    $rounds = 0;
    $stop = function () use (&$go, &$rounds): void {
        $rounds++;
        if ($rounds === 2) {
            $go = false;
        }
    };
    while ($go) {
        $stop();
        show($rounds === 1);
        show($go === true);
    }
    show($rounds === 2);
}

function handedOn(): void
{
    $go = true;
    $stop = function () use (&$go): void {
        $go = false;
    };
    while ($go) {
        call_user_func($stop);
        show($go === true);
    }
}

function calledInside(): void
{
    $go = true;
    $clear = function () use (&$go): void {
        $go = false;
    };
    $stop = function () use ($clear): void {
        $clear();
    };
    while ($go) {
        $stop();
        show($go === true);
    }
}

final class Bell
{
    public function ring(): void
    {
        echo 'ring', "\n";
    }
}

function rungOnce(): void
{
    $go = true;
    $bell = new Bell();
    $stop = function () use (&$go): void {
        $go = false;
    };
    while ($go) {
        $bell->ring();
        $bell = null;
        $stop();
    }
}

function boundAnew(): void
{
    $go = true;
    $stop = function () use (&$go): void {
        $go = false;
    };
    unset($go);
    $go = true;
    $start = function () use (&$go): void {
        $go = true;
    };
    $stop();
    show($go === false);
    $start();
}

function boundStatic(): void
{
    $go = 'a';
    $stop = function () use (&$go): void {
        $go = 'b';
    };
    static $go = 'c';
    $start = function () use (&$go): void {
        $go = 'd';
    };
    $stop();
    show($go === 'b');
    $start();
}

function thrownBefore(bool $fails): void
{
    $go = true;
    $stop = function () use (&$go, $fails): void {
        if ($fails) {
            throw new \RuntimeException();
        }
        $go = false;
    };
    try {
        $stop();
    } catch (\RuntimeException) {
        show($go === false);
    }
}

function returnedBefore(bool $skips): void
{
    $go = true;
    $stop = function () use (&$go, $skips): void {
        if ($skips) {
            return;
        }
        $go = false;
    };
    $stop();
    show($go === false);
}

function otherwiseNamed(): void
{
    $go = true;
    $stop = function () use (&$go): void {
        $go = false;
    };
    $same = &$stop;
    $same = function (): void {};
    $stop();
    show($go === false);
}

stopped();
counted();
handedOn();
calledInside();
rungOnce();
boundAnew();
boundStatic();
thrownBefore(true);
returnedBefore(true);
otherwiseNamed();
