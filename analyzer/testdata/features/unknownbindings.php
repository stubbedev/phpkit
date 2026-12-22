<?php

namespace Unknownbindings;

use DateTimeInterface;
use function PHPStan\dumpType;

class Unit
{
    public function add(int|string $unit, int $value = 1): static
    {
        return $this;
    }

    /** @param int|string $unit */
    public function forward($unit, int $value = 1): static
    {
        dumpType(func_get_args());
        return $this->add(...\func_get_args());
    }

    /** @param array<string, mixed> $infos */
    protected function infos(array &$infos): void
    {
        if ($this instanceof DateTimeInterface) {
            $infos['a'] ??= $this->tzName ?? $this->setting ?? $this->timezone ?? null;
            echo $this->other;
        }
        $infos['b'] = $this->absent ?? null;
        $infos['c'] = $this->absent ?? $this->gone;
    }
}

final class Closed
{
    /** @return array<mixed> */
    public function infos(): array
    {
        return [$this->absent ?? null, isset($this->gone)];
    }
}

trait Opened
{
    /** @return mixed */
    public function hidden()
    {
        if ($this instanceof DateTimeInterface) {
            return $this->tzName ?? $this->timezone ?? null;
        }
        return null;
    }
}

final class Uses
{
    use Opened;
}

class UsesOpen
{
    use Opened;
}

class Binds
{
    public function unknown(mixed $redis): void
    {
        if ($redis instanceof \Absent\Client) {
            $options = clone $redis->getOptions();
            dumpType($options);
            \Closure::bind(function () { $this->options['exceptions'] = false; }, $options, $options)();
        }
        \Closure::bind(function () { $this->options['exceptions'] = false; }, $redis, $redis)();
        \Closure::bind(function () { dumpType($this); }, $redis)();
    }
}

function parse(string $dsn, string $scheme): void
{
    preg_replace_callback('#^'.$scheme.':(//)?(?:(?:(?<user>[^:@]*+):)?(?<password>[^@]*+)@)?#', static function ($m) {
        dumpType($m);
        if (isset($m['password'])) {
            dumpType($m);
            return $m['user'];
        }
        return '';
    }, $dsn);
    if (preg_match('#^(?:(?<user>[^:@]*+):)?(?<password>[^@]*+)?$#', $dsn, $m)) {
        dumpType($m);
        if (isset($m['password'])) {
            dumpType($m);
            echo $m['user'];
        }
    }
}

