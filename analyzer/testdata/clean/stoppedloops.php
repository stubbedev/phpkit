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

stopped();
counted();
handedOn();
calledInside();
