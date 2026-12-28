<?php

declare(strict_types=1);

namespace OutputHandlers;

function nested(string $buffer): string
{
    ob_start();

    return $buffer;
}

function shown(string $buffer): string
{
    return (string) highlight_string($buffer, true);
}

function plain(string $buffer): string
{
    return strtoupper($buffer) . ob_get_level() . print_r([1], true) . var_export($buffer, true) . ob_get_contents();
}

function later(string $buffer): string
{
    $later = function (): void {
        ob_start();
    };

    return is_callable($later) ? $buffer : '';
}

final class Handles
{
    public function __invoke(string $buffer): string
    {
        output_add_rewrite_var('name', $buffer);

        return $buffer;
    }

    public function handle(string $buffer): string
    {
        return php_strip_whitespace(__FILE__) . $buffer;
    }

    public static function trims(string $buffer): string
    {
        return trim($buffer);
    }

    public function starts(): void
    {
        ob_start([$this, 'handle']);
        ob_start($this->handle(...));
        ob_start([self::class, 'trims']);
    }
}

function starts(): void
{
    ob_start(function (): string {
        ob_start();

        return '';
    });
    ob_start(static fn(string $buffer): string => $buffer . ob_get_flush());
    ob_start(static fn(string $buffer): string => $buffer . ob_get_clean());
    ob_start(static fn(string $buffer): string => ob_end_clean() ? $buffer : '');
    ob_start('OutputHandlers\nested');
    ob_start(shown(...));
    ob_start(new Handles());
    ob_start('OutputHandlers\plain');
    ob_start('OutputHandlers\later');
    ob_start(plain(...), 1);
    ob_start(static fn(string $buffer): string => str_replace('a', 'b', $buffer));
    ob_start(null);
    ob_start();
}
