<?php

namespace App\Implicit;

final class Names
{
    public function name(string $name): string
    {
        return $name;
    }

    /** @param list<string> $values */
    public function typed(array $values): string
    {
        return $this->name($values[0]);
    }

    /** @param array<int, mixed> $values */
    public function explicit(array $values): string
    {
        return $this->name($values[0]);
    }

    public function untyped($value): string
    {
        return $this->name($value);
    }

    public function decoded(string $json): string
    {
        $data = json_decode($json, true);
        return $this->name($data['name']);
    }

    /** @param iterable<string> $values */
    public function iterated(iterable $values): ?string
    {
        if ($values instanceof \Traversable) {
            $values = iterator_to_array($values);
        }
        return array_shift($values);
    }
}

final class Globbing
{
    /** @param array<string>|null $resource */
    public function glob(string $pattern, ?array &$resource = null): string
    {
        $resource = [$pattern];
        return $pattern;
    }

    public function load(string $pattern): string
    {
        return $this->glob($pattern, $globbed);
    }
}

final class Matching
{
    /** @return array<mixed> */
    public function matched(string $text, int $flags): array
    {
        $match = $flags > 0 ? 'preg_match_all' : 'preg_match';
        $match('/\w+/', $text, $matches, $flags | PREG_UNMATCHED_AS_NULL);
        return $matches;
    }
}

final class Splicing
{
    /** @param array<mixed> $row */
    public function position(array $row): int
    {
        return count($row);
    }

    /** @param array<int, mixed> $rows */
    public function insert(array $rows, int $at): void
    {
        if (isset($rows[$at]) && is_array($rows[$at])) {
            array_splice($rows[$at], $this->position($rows[$at]), 0, ['cell']);
        }
    }
}

final class Streams
{
    /** @return resource */
    public function opened()
    {
        static $stream;

        if ($stream) {
            return $stream;
        }

        $stream = fopen('php://stdout', 'w');
        if (false === $stream) {
            throw new \RuntimeException('closed');
        }

        return $stream;
    }

    public function counted(): int
    {
        static $count = 0;

        return ++$count;
    }

    public function enclosed(): \Closure
    {
        return function (): int {
            static $count = 0;

            return $count;
        };
    }

    public function dynamic(string $name): string
    {
        static $cache;

        $$name = 'value';

        return $cache;
    }
}

final class Invocations
{
    /**
     * @param string|list<string> $text
     */
    public function cut($text, int $start): string
    {
        $cut = function ($text, $start): string {
            return mb_substr($text, $start);
        };
        if (!is_array($text)) {
            return $cut($text, $start);
        }
        $out = '';
        foreach ($text as $line) {
            $out .= $cut($line, 0);
        }

        return $out;
    }

    public function returned(): \Closure
    {
        $cut = fn ($text) => mb_substr($text, 1);
        $cut('text');

        return $cut;
    }
}

final class Receivers
{
    public function untyped($value): int
    {
        $value->call();
        $seen = [$value->read, $value['offset']];
        foreach ($value as $item) {
            $seen[] = $item;
        }
        return count($seen);
    }
}
