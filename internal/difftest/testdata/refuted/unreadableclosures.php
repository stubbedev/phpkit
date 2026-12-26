<?php

use Symfony\Component\ErrorHandler\DebugClassLoader;

final class UnreadableStream
{
    public const SOURCE = "<?php\n\nnamespace Unreadable;\n\nuse ArrayObject;\nuse ArrayIterator as Iterated;\n\nclass Closures\n{\n    public function made()\n    {\n        return function () {\n            return;\n        };\n    }\n}\n";

    public static bool $readable = true;
    public $context;
    private int $read = 0;

    public function stream_open(): bool
    {
        return self::$readable;
    }

    public function stream_read(int $count): string
    {
        $part = substr(self::SOURCE, $this->read, $count);
        $this->read += strlen($part);

        return $part;
    }

    public function stream_eof(): bool
    {
        return $this->read >= strlen(self::SOURCE);
    }

    public function stream_stat(): array
    {
        return $this->url_stat();
    }

    public function stream_set_option(): bool
    {
        return false;
    }

    public function url_stat(): array
    {
        return ['mode' => 0100444, 'size' => strlen(self::SOURCE)];
    }
}

stream_wrapper_register('unreadable', UnreadableStream::class);
require 'unreadable://closures';
$loader = new DebugClassLoader(static function (): void {});
(new ReflectionProperty($loader, 'patchTypes'))->setValue($loader, ['php' => '8.4', 'deprecations' => true, 'force' => 'docblock']);
$used = new ReflectionMethod($loader, 'getUseStatements');
$fix = new ReflectionMethod($loader, 'fixReturnStatements');
$lines = [];
set_error_handler(static function (int $level, string $message, string $file, int $line) use (&$lines): bool {
    $lines[$line] = true;

    return true;
});
$fix->invoke($loader, new ReflectionMethod('Unreadable\Closures', 'made'), 'mixed');
$read = $used->invoke($loader, 'unreadable://closures') === ['Unreadable\\', 4, ['ArrayObject' => 'ArrayObject', 'Iterated' => 'ArrayIterator']];
$silent = $lines === [];

UnreadableStream::$readable = false;
$fix->invoke($loader, new ReflectionMethod('Unreadable\Closures', 'made'), 'mixed');
$failed = array_keys($lines);
$refused = false;
try {
    $used->invoke($loader, 'unreadable://closures');
} catch (TypeError $error) {
    $refused = str_starts_with($error->getMessage(), 'count(): Argument #1');
}
restore_error_handler();
stream_wrapper_unregister('unreadable');

$source = file($fix->getFileName());
$at = static fn (string $code): int => array_find_key($source, static fn (string $line): bool => str_contains($line, $code)) + 1;

return $read && $silent && $refused
    && in_array($at('$inClosure = str_contains($code[$i]'), $failed, true)
    && !in_array($at('$braces += substr_count($code[$i]'), $failed, true);
