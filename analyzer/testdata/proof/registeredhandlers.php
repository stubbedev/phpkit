<?php

namespace RegisteredHandlers;

final class Seen
{
    public static int $warnings = 0;

    /** @var list<string> */
    public array $classes = [];

    public function load(string $class): void
    {
        $this->classes[] = $class;
    }
}

function counting(): void
{
    set_error_handler(function (int $level, string $message): bool {
        Seen::$warnings++;
        return true;
    });
}

function throwing(): void
{
    set_error_handler(function (int $level, string $message): bool {
        throw new \RuntimeException($message, $level);
    });
}

function restored(): void
{
    set_error_handler(null);
    ob_start();
    ob_start(null, 10);
}

function loading(Seen $seen): void
{
    spl_autoload_register($seen->load(...));
    spl_autoload_register([$seen, 'load']);
    spl_autoload_register();
}

function printing(int &$printed): void
{
    ob_start(function (string $text) use (&$printed): string {
        $printed += strlen($text);
        return $text;
    });
    ob_start(static fn (string $text): string => trim($text));
}

function interrupted(callable $handler): void
{
    pcntl_signal(SIGTERM, $handler);
    pcntl_signal(SIGINT, SIG_IGN);
}

$printed = 0;
counting();
$before = Seen::$warnings;
$missing = [];
$read = @$missing['any'];
echo $before === Seen::$warnings ? 'same' : 'other';
