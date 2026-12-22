<?php

namespace Features\Deprecations;

function implicitNull(int $x = null, ?int $y = null, $z = null): void
{
}

function requiredAfter(int $a = 1, int $b, ?int $c = null, int $d): void
{
}

function requiredAfterNull(int $a = null, int $b): void
{
}

function requiredAfterNullable(?int $a = null, int $b): void
{
}
$closure = function (int $x = null): void {
};
$arrow = fn (int $x = null) => $x;

/** @param array<mixed> $list */
function keys(float $f, ?string $n, array $list, bool $b): void
{
    $list[1.5];
    $list[$f];
    $list[null];
    $list[$n];
    $list[$b];
    echo $list[null];
}

function casts(string $s): void
{
    var_dump((integer) $s, (boolean) $s, (double) $s, (binary) $s);
    var_dump((int) $s, (bool) $s, (float) $s, (string) $s);
}

function backtick(): void
{
    echo `ls`;
}

function finally_(): int
{
    try {
        return 1;
    } finally {
        return 2;
    }
}

class OldSerializable implements \Serializable
{
    public function serialize(): string
    {
        return '';
    }

    public function unserialize($data): void
    {
    }
}

class Tentative implements \ArrayAccess, \IteratorAggregate, \Countable
{
    public function offsetExists($offset)
    {
        return true;
    }

    public function offsetGet($offset)
    {
        return 1;
    }

    #[\ReturnTypeWillChange]
    public function offsetSet($offset, $value)
    {
    }

    public function offsetUnset($offset)
    {
    }

    public function getIterator()
    {
        return new \ArrayIterator([]);
    }

    public function count()
    {
        return 1;
    }
}

final class FinalPrivate
{
    final private function f(): void
    {
    }

    final private function __construct()
    {
        $this->f();
    }
}

class DynamicProperties
{
}

function dynamic(DynamicProperties $d): void
{
    $d->x = 1;
}

define('CI', 1, true);
define('OK', 1);
define('CI2', 1, false);

function interpolations(string $name): string
{
    return "${name} ${'name'}";
}

function switches(int $i): int
{
    switch ($i) {
        case 1;
            return 1;
        default:
            return 2;
    }
}

function funcs(array $pairs): void
{
    utf8_encode('a');
    strftime('%Y');
    \mhash(1, 'a');
    \FILTER_SANITIZE_STRING;
    curl_close(curl_init());
    each($pairs);
    create_function('', '');
}
function voidParam(array $x): void
{
    if ("abc" == 0) {
        echo 'x';
    }
    if ("1" == 1) {
        echo 'y';
    }
    if (null == false) {
        echo 'z';
    }
}

class Legacy
{
    public function Legacy()
    {
    }
}

class CallsStatic
{
    public function i(): void
    {
    }

    public static function s(): void
    {
        self::i();
    }
}
