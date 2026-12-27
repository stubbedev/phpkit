<?php

declare(strict_types=1);

namespace OutsideWrites;

final class Holder
{
    public ?\Closure $call = null;
}

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function captured(): void
{
    $go = true;
    $stop = function () use (&$go): void {
        $go = false;
    };
    $all = function () use ($stop, &$go): void {
        $go = true;
        $stop();
        show($go === false);
        $go = true;
        call_user_func($stop);
        show($go === true);
    };
    $all();
}

/** @param array{call: \Closure} $items */
function given(bool &$go, \Closure $stop, Holder $holder, array $items): void
{
    $go = true;
    $stop();
    show($go === true);
    $go = true;
    call_user_func($stop);
    show($go === true);
    $go = true;
    array_map($stop, [1]);
    show($go === true);
    $go = true;
    if ($holder->call !== null) {
        ($holder->call)();
    }
    show($go === true);
    $go = true;
    $items['call']();
    show($go === true);
    $go = true;
    $stop->call($holder);
    show($go === true);
}

function shared(\Closure $stop): void
{
    global $sharedGo;
    $sharedGo = true;
    $stop();
    show($sharedGo === true);
}

function remembered(?\Closure $stop): ?\Closure
{
    static $go = null;
    if ($stop === null) {
        return function () use (&$go): void {
            $go = false;
        };
    }
    $go = true;
    $stop();
    show($go === true);
    return null;
}

/** @param array{go: bool} $state */
function within(array &$state, \Closure $stop): void
{
    $state['go'] = true;
    $stop();
    show($state['go'] === true);
}

function tested(int|string &$value, \Closure $change): void
{
    if (is_int($value)) {
        $change();
        show(is_int($value));
    }
}

captured();
$go = true;
$holder = new Holder();
$stop = function () use (&$go): void {
    $go = false;
};
$holder->call = $stop;
given($go, $stop, $holder, ['call' => $stop]);
shared(function (): void {
    global $sharedGo;
    $sharedGo = false;
});
remembered(remembered(null));
$state = ['go' => true];
within($state, function () use (&$state): void {
    $state['go'] = false;
});
$value = 1;
tested($value, function () use (&$value): void {
    $value = 'text';
});
