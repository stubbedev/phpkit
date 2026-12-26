<?php

declare(strict_types=1);

use Symfony\Component\ErrorHandler\ErrorRenderer\HtmlErrorRenderer;

error_clear_last();

$fail = static fn (int $depth, Closure $self): never => $depth === 0 ? throw new RuntimeException('failed') : $self($depth - 1, $self);
$traced = static function (int $depth) use ($fail): Throwable {
    try {
        array_map(static fn (int $depth) => $fail($depth, $fail), [$depth]);
    } catch (Throwable $error) {
        return $error;
    }
};
$frames = static fn (Throwable $error): int => substr_count((new HtmlErrorRenderer(true))->render($error)->getAsString(), 'class="trace-line ');

return $frames($traced(0)) === count($traced(0)->getTrace()) + 1
    && $frames($traced(5)) === count($traced(5)->getTrace()) + 1
    && error_get_last() === null;
