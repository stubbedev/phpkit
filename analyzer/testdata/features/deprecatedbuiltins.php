<?php

/** @extends ArrayIterator<int, string> */
final class PaintedWords extends ArrayIterator
{
    public function order(): void
    {
        $this->asort();
        parent::ksort();
    }

    public function natsort(): true
    {
        return true;
    }
}

final class Encoder
{
    public function encode(string $text): string
    {
        return utf8_encode($text);
    }

    public function encoder(): Closure
    {
        return utf8_encode(...);
    }

    public function escaped(string $text): string
    {
        return htmlspecialchars($text);
    }

    public function version(): int
    {
        return PHP_VERSION_ID < 80200 ? strlen(utf8_encode('a')) : strlen('a');
    }

    public function guarded(string $text): string
    {
        if (PHP_VERSION_ID >= 80200) {
            return $text;
        }

        return utf8_encode($text);
    }

    public function compared(string $text): string
    {
        if (version_compare(PHP_VERSION, '8.2', '<')) {
            return utf8_encode($text);
        }

        return $text;
    }

    public function chosen(): int
    {
        return \PHP_VERSION_ID < 80500 ? PDO::MYSQL_ATTR_INIT_COMMAND : Pdo\Mysql::ATTR_INIT_COMMAND;
    }

    public function later(string $text): string
    {
        $encode = static fn (string $part): string => PHP_VERSION_ID < 80200 ? utf8_encode($part) : $part;

        return PHP_VERSION_ID >= 80100 ? utf8_encode($text) : $encode($text);
    }

    public function existing(string $text): string
    {
        return function_exists('utf8_encode') ? utf8_encode($text) : $text;
    }
}

/** @return list<int> */
function deprecatedConstants(): array
{
    return [E_STRICT, FILTER_SANITIZE_STRING, MHASH_MD5, E_DEPRECATED, SORT_LOCALE_STRING, SORT_STRING, ENCHANT_ISPELL];
}

/** @return list<mixed> */
function deprecatedClassConstants(): array
{
    return [NumberFormatter::TYPE_CURRENCY, NumberFormatter::TYPE_DOUBLE, PDO::MYSQL_ATTR_INIT_COMMAND, PDO::ATTR_ERRMODE, DATE_RFC7231, DateTimeInterface::RFC7231];
}

/** @param SplObjectStorage<object, mixed> $storage */
function deprecatedMethods(PDO $pdo, mysqli $mysqli, SplObjectStorage $storage, ReflectionProperty $property, PaintedWords $words, object $any): void
{
    $pdo->sqliteCreateFunction('f', 'strlen');
    $mysqli->ping();
    $storage->attach($any);
    $storage->offsetSet($any);
    $property->setAccessible(true);
    $detach = $storage->detach(...);
    $detach($any);
    $words->uasort('strcmp');
    $words->natsort();
}

/** @param resource $connection */
function deprecatedExtensions($connection, EnchantBroker $broker, EnchantDictionary $dictionary): void
{
    enchant_broker_free_dict($dictionary);
    ocicommit($connection);
    oci_commit($connection);
    odbc_close($connection);
}

function deprecatedAliases(mixed $value): bool
{
    return is_long($value) || is_integer($value) || is_int($value);
}
