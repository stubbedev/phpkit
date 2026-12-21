<?php
namespace Callables;

final class Fin
{
    public function inst(): void {}
    public static function sm(): void {}
}

class Open
{
    public static function sm(): void {}
}

/** @param callable-string $c */
function cs(string $c): void {}

function c(callable $c): void {}

function calls(): void
{
    cs('Callables\Fin::missing');
    cs('Callables\Fin::sm');
    cs('Callables\Fin::inst');
    cs('Callables\Open::missing');
    cs('Callables\Nope::missing');
    cs('strlen');
    cs('nope_function');
    c('Callables\Fin::missing');
    c('Callables\Fin::sm');
    c('Callables\Fin::inst');
    c('Callables\Open::missing');
    c('Callables\Nope::missing');
    c('strlen');
    c('nope_function');
}

function invoked(): void
{
    $missing = 'Callables\Fin::missing';
    $missing();
    $open = 'Callables\Open::missing';
    $open();
    $static = 'Callables\Fin::sm';
    $static();
}
