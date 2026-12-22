<?php

namespace App\Builtins;

function takesString(string $text): string
{
    return $text;
}

function shell(string $command): void
{
    shell_exec($command);
    var_dump($command);
}

/** @param list<string> $patterns */
function patterns(string $pattern, array $patterns, string $number, string $text): void
{
    preg_match($pattern, $text);
    preg_match('/' . $pattern . '/', $text);
    preg_replace($patterns, '', $text);
    echo bcdiv($number, '2');
    echo bcdiv('4', '2');
    new \DateTimeZone($text);
    new \DateTimeZone('UTC');
    preg_match(<<<'EOF'
        /a
        b/x
        EOF, $text);
}

/** @return string[] */
function lazily(): iterable
{
    yield 'a';
}

/** @return iterable<string> */
function lazy(): iterable
{
    yield 'a';
}

/** @param null|callable(int, int): int $callback */
function called(?callable $callback): int
{
    $callback = $callback ?? fn (int $x): int => $x;

    return $callback(1, 2);
}

class Size extends \SplFileInfo
{
    public function getSize(): int
    {
        return 1;
    }

    /** @psalm-capabilities read-props */
    public function getFilename(): string
    {
        return 'x';
    }
}

class Magic
{
    public function __call(string $name, array $arguments): mixed
    {
        return $name;
    }

    public function __get(string $name): mixed
    {
        return $name;
    }
}

function magic(Magic $magic): void
{
    $magic->unknown();
    echo takesString((string) $magic->missing);
}

function element(\DOMElement $element, \DOMNode $node): string
{
    return sprintf('%s', $element->localName) . sprintf('%s', $node->localName);
}
