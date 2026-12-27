<?php

namespace ForeignUnknown;

function show(bool $holds): void
{
    echo $holds ? 'true' : 'false', "\n";
}

function converted(bool &$go, mixed $any): void
{
    $go = true;
    echo 'x' . $any;
    show($go === true);
    $go = true;
    echo "$any";
    show($go === true);
    $go = true;
    echo $any;
    show($go === true);
    $go = true;
    echo strval($any);
    show($go === true);
    $go = true;
    echo (string) $any;
    show($go === true);
    $go = true;
    echo sprintf('%s', $any);
    show($go === true);
    $go = true;
    echo trim($any);
    show($go === true);
    $go = true;
    show($any == 'q');
    show($go === true);
    $go = true;
    show(in_array('q', [$any]));
    show($go === true);
}

function reached(bool &$go, object $any): void
{
    $go = true;
    echo isset($any->nope);
    show($go === true);
    $go = true;
    unset($any->nope);
    show($go === true);
    $go = true;
    $copy = clone $any;
    show($copy instanceof \Countable);
    show($go === true);
}

function counted(bool &$go, \Countable&\Traversable $any): void
{
    $go = true;
    echo count($any);
    show($go === true);
    $go = true;
    foreach ($any as $_) {
    }
    show($go === true);
}

/** @param \ArrayAccess<string, string> $any */
function offsets(bool &$go, \ArrayAccess $any): void
{
    $go = true;
    echo $any['k'];
    show($go === true);
    $go = true;
    unset($any['k']);
    show($go === true);
}

function interfaces(bool &$go, \Countable $all, \Stringable $text): void
{
    $go = true;
    echo $all->count();
    show($go === true);
    $go = true;
    echo 'x' . $text;
    show($go === true);
}
