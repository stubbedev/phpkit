<?php

namespace StatedCallables;

function opaque(callable $given, \Closure $closure): void
{
    \header_register_callback($given);
    \header_register_callback($closure);
    \pcntl_signal(\SIGTERM, $given);
    \ob_start($given);
}

function told(): void
{
    \header_register_callback(static function (): void {});
    \header_register_callback('headers_sent');
    \pcntl_signal(\SIGTERM, static fn (int $signal): bool => $signal > 1);
    \pcntl_signal(\SIGTERM, \SIG_IGN);
    \ob_start(static fn (string $text): string => $text);
    \ob_start(null);
}
