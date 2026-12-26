<?php

namespace Symfony\Component\Process\Pipes;

final class LockWatch
{
    /** @var array<int, true> */
    public static array $locks = [];
    public static ?\Closure $interrupt = null;
    public static int $steps = 0;
    public static int $locked = 0;
    public static bool $closed = false;
    public static ?string $directory = null;

    public static function step(mixed $handle): void
    {
        if (isset(self::$locks[get_resource_id($handle)])) {
            ++self::$locked;
            self::$closed = self::$closed || !\is_resource($handle);
        }
        self::pause();
    }

    public static function pause(): void
    {
        if (self::$steps-- === 0 && self::$interrupt !== null) {
            (self::$interrupt)();
        }
    }
}

function sys_get_temp_dir(): string
{
    return LockWatch::$directory ?? \sys_get_temp_dir();
}

function fopen(string $file, string $mode)
{
    $handle = \fopen($file, $mode);
    if (\is_resource($handle) && str_ends_with($file, '.lock')) {
        LockWatch::$locks[get_resource_id($handle)] = true;
    }

    return $handle;
}

function flock($handle, int $operation): bool
{
    LockWatch::step($handle);
    try {
        return \flock($handle, $operation);
    } finally {
        LockWatch::pause();
    }
}

function fclose($handle): bool
{
    LockWatch::step($handle);
    try {
        return \fclose($handle);
    } finally {
        LockWatch::pause();
    }
}

function ftruncate($handle, int $size): bool
{
    LockWatch::pause();

    return \ftruncate($handle, $size);
}

function stream_get_contents($handle, ?int $length, int $offset): string|false
{
    LockWatch::pause();

    return \stream_get_contents($handle, $length, $offset);
}

$directory = \sys_get_temp_dir().'/phpkit-locks-'.getmypid();
mkdir($directory);
LockWatch::$directory = $directory;
$files = [];
$ends = [
    static fn (WindowsPipes $pipes) => $pipes->close(),
    static fn (WindowsPipes $pipes) => $pipes->readAndWrite(false, true),
    static fn (WindowsPipes $pipes) => $pipes->readAndWrite(false),
];
$attempt = static function (\Closure $end, WindowsPipes $pipes): void {
    try {
        $end($pipes);
    } catch (\TypeError) {
    }
};
foreach ($ends as $first) {
    foreach ($ends as $between) {
        foreach ([true, false] as $caught) {
            for ($step = 0; $step < 20; ++$step) {
                $pipes = new WindowsPipes('', true);
                $files += array_flip($pipes->getFiles());
                LockWatch::$steps = $step;
                LockWatch::$interrupt = static fn () => $caught ? $attempt($between, $pipes) : $between($pipes);
                $attempt($first, $pipes);
                LockWatch::$interrupt = null;
                foreach ($ends as $last) {
                    $attempt($last, $pipes);
                }
                $attempt(static fn (WindowsPipes $pipes) => $pipes->__destruct(), $pipes);
                (new \ReflectionProperty($pipes, 'fileHandles'))->setValue($pipes, []);
                unset($pipes);
            }
        }
    }
}
foreach (array_keys($files) as $file) {
    foreach ([$file, $file.'.lock'] as $left) {
        if (is_file($left)) {
            unlink($left);
        }
    }
}
LockWatch::$directory = null;
rmdir($directory);
$handles = new \ReflectionProperty(WindowsPipes::class, 'lockHandles');

return LockWatch::$locked > 1000 && !LockWatch::$closed && $handles->isPrivate();
