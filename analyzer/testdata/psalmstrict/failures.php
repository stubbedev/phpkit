<?php

namespace App\Failures;

function takesString(string $text): string
{
    return $text;
}

function failures(string $path): void
{
    takesString(tempnam($path, 'x'));
    takesString(getcwd());
    takesString(json_encode($path));
    takesString(realpath($path));
}

function rebound(object $to): mixed
{
    return \Closure::bind(fn () => 1, $to)();
}
