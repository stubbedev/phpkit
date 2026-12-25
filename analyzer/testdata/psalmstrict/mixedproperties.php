<?php

namespace MixedProperties;

use Absent\Client;
use Absent\Language;

interface Source
{
    public function get(string $key): mixed;
}

class Initialized
{
    protected int $size;

    public function __construct(Client $client, Source $source)
    {
        $this->size = $source->get('size');
    }

    public function skipped(Client $client, Source $source): void
    {
        $value = $source->get('size');
        echo gettype($value);
    }
}

class Prepared
{
    protected int $size = 0;

    public function __construct(Client $client, Source $source)
    {
        $value = $source->get('size');
        echo gettype($value);
    }
}

final class Reader
{
    private Language $language;

    private \Countable $counted;

    /** @var array */
    private $items = [];

    public function guarded(): Language
    {
        if (!class_exists(Language::class)) {
            throw new \LogicException('x');
        }
        $this->language = new Language();

        return $this->language;
    }

    public function counted(Source $source): \Countable
    {
        return $this->counted ??= $source->get('counted');
    }

    public function named(Source $source): string
    {
        if ($name = $source->get('name') ?? false) {
            return gettype($name);
        }

        return 'none';
    }

    public function written(): void
    {
        write($this->items);
    }

    public function captured(): array
    {
        $codes = [];
        /** @param Client[] $clients */
        $collect = static function (array $clients) use (&$codes): void {
            foreach ($clients as $client) {
                $code = $client->code;
                $codes[] = gettype($code);
            }
        };
        /** @param Client[] $clients */
        $show = static function (array $clients): void {
            foreach ($clients as $client) {
                $code = $client->code;
                echo gettype($code);
            }
        };
        $collect([]);
        $show([]);

        return $codes;
    }
}

/** @param mixed $target */
function write(&$target): void
{
    $target = 1;
}

function running(\CurlMultiHandle $handle): int
{
    curl_multi_exec($handle, $running);

    return $running;
}
