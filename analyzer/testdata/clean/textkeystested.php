<?php

class Sender
{
    public function send(int $x): int
    {
        return $x;
    }
}

/** @param array<string, Sender> $s */
function take(array $s): void {}

/** @param array<string, Sender> $s */
function ternary(array $s): void
{
    foreach ($s as $alias => $sender) {
        echo is_string($alias) ? $alias : 'none';
    }
    take($s);
}

/** @param array<string, Sender> $s */
function branch(array $s): void
{
    foreach ($s as $alias => $sender) {
        if (is_int($alias)) {
            echo $alias;
        }
    }
    take($s);
}

/** @param iterable<string, Sender> $s */
function fromIterable(iterable $s): void
{
    $s = is_array($s) ? $s : iterator_to_array($s);
    foreach ($s as $alias => $sender) {
        echo is_string($alias) ? $alias : 'none';
    }
    take($s);
}

/** @param iterable<string, Sender> $s */
function untested(iterable $s): void
{
    $s = is_array($s) ? $s : iterator_to_array($s);
    foreach ($s as $alias => $sender) {
    }
    take($s);
}

/** @param array<string, Sender> $s */
function continued(array $s): void
{
    $n = [];
    foreach ($s as $alias => $sender) {
        if (is_int($alias)) {
            continue;
        }
        $n[$alias] = $sender;
    }
    take($n);
    take($s);
}

/** @param array<string, Sender> $s */
function writtenAfter(array $s): void
{
    $n = [];
    foreach ($s as $alias => $sender) {
        echo is_string($alias) ? 'a' : 'b';
        $n[$alias] = $sender;
    }
    take($n);
}

/** @param array<string, Sender> $s */
function firstKey(array $s): string
{
    $k = array_key_first($s);
    if (is_int($k)) {
        echo 'x';
    }
    return $k ?? '';
}

/** @param array<string, Sender> $s */
function elseifs(array $s): void
{
    $n = [];
    foreach ($s as $alias => $sender) {
        if ($alias === 'a') {
            echo 'a';
        } elseif (is_int($alias)) {
            echo $alias + 1;
        } elseif (is_string($alias)) {
            echo $alias;
        }
        $n[$alias] = $sender;
    }
    take($s);
    take($n);
}

/** @param array<string, Sender> $s */
function matched(array $s): void
{
    $n = [];
    foreach ($s as $alias => $sender) {
        echo match (true) {
            is_int($alias) => 'int',
            is_string($alias) => $alias,
        };
        $n[$alias] = $sender;
        $same = match (true) {
            is_int($alias) => $alias,
            default => $alias,
        };
        $n[$same] = $sender;
    }
    take($s);
    take($n);
}

/** @param array<string, Sender> $s */
function switched(array $s): void
{
    $n = [];
    foreach ($s as $alias => $sender) {
        switch (true) {
            case is_int($alias):
                echo 'int';
                break;
            default:
                echo $alias;
        }
        switch ($alias) {
            case 'a':
                echo 'a';
                break;
            case 'b':
                echo 'b';
        }
        $n[$alias] = $sender;
    }
    take($s);
    take($n);
}

/**
 * @param array<string, Sender> $s
 * @param array<string, Sender> $t
 */
function nested(array $s, array $t): void
{
    $n = [];
    foreach ($s as $alias => $sender) {
        foreach ($t as $other => $to) {
            if (is_int($other) || is_int($alias)) {
                echo 'x';
            }
            $n[$other] = $to;
        }
        $n[$alias] = $sender;
    }
    take($s);
    take($t);
    take($n);
}

class Senders
{
    /** @var array<string, Sender> */
    private array $senders = [];
    private string $last = '';

    public function each(): void
    {
        foreach ($this->senders as $alias => $sender) {
            echo is_string($alias) ? $alias : 'none';
            $this->senders[$alias] = new Sender();
            $this->last = $alias;
        }
        take($this->senders);
    }

    public function renewed(): void
    {
        foreach ($this->senders as $alias => $sender) {
            if (is_int($alias)) {
                $this->senders[$alias] = new Sender();
            }
        }
        take($this->senders);
    }

    public function last(): string
    {
        return $this->last;
    }

    /** @return array<string, Sender> */
    public function all(): array
    {
        foreach ($this->senders as $alias => $sender) {
            if (!is_string($alias)) {
                echo 'none';
            }
        }
        return $this->senders;
    }
}

/**
 * @param array<string, Sender> $s
 * @return Generator<string, Sender>
 */
function generated(array $s): Generator
{
    foreach ($s as $alias => $sender) {
        if (is_int($alias)) {
            echo 'int';
        }
        yield $alias => $sender;
    }
    take($s);
}

/** @param array<string, Sender> $s */
function chained(array $s, bool $b): void
{
    $n = [];
    foreach ($s as $alias => $sender) {
        if ($b && is_int($alias)) {
            echo 'a';
        }
        if ($b || is_string($alias)) {
            echo 'b';
        }
        if (is_string($alias) && $alias !== '' && $b) {
            echo 'c';
        }
        $n[$alias] = $sender;
    }
    take($s);
    take($n);
}

/** @param array<string, Sender> $s */
function skipped(array $s, bool $b): void
{
    $n = [];
    foreach ($s as $alias => $sender) {
        if (!is_string($alias)) {
            if ($b) {
                continue;
            }
            echo 'int';
        }
        $n[$alias] = $sender;
    }
    take($s);
    take($n);
}

/**
 * @param array<string, Sender> $s
 * @return list<string>
 */
function returnedKeys(array $s): array
{
    $keys = [];
    foreach (array_keys($s) as $key) {
        if (is_int($key)) {
            echo 'int';
        }
        $keys[] = $key;
    }
    return $keys;
}

/** @param array<string, Sender> $s */
function keyOf(array $s): ?string
{
    $k = array_key_first($s);
    while (is_int($k)) {
        array_shift($s);
        $k = array_key_first($s);
    }
    take($s);
    return $k;
}

/** @param array<string, Sender> $s */
function handledByEach(array $s): void
{
    foreach ($s as $alias => $sender) {
        echo match (true) {
            is_int($alias) => 1,
            is_string($alias) => $alias,
        };
        if (is_int($alias)) {
            echo 1;
        } elseif (is_string($alias)) {
            echo 2;
        }
        take([$alias => $sender]);
    }
}

/** @param array<string, Sender> $s */
function returnedByBranch(array $s): ?string
{
    $given = static function () use ($s) {
        $k = array_key_first($s);
        if (is_int($k)) {
            return $k;
        }
        return $k;
    };
    return $given();
}

/** @param array<string, Sender> $s */
function writtenAsInteger(array $s): void
{
    foreach ($s as $alias => $sender) {
        if (is_int($alias)) {
            $s[$alias] = new Sender();
        }
        if ($alias === 5) {
            echo $alias;
        }
        if (is_numeric($alias)) {
            echo $alias;
        }
    }
    take($s);
}

/** @param array<string, Sender> $s */
function dropped(array $s): void
{
    foreach ($s as $alias => $sender) {
        if (is_int($alias)) {
            unset($s[$alias]);
        }
    }
    take($s);
}

/** @param array<string, Sender> $s */
function writtenInBoth(array $s): void
{
    $n = [];
    foreach ($s as $alias => $sender) {
        if (is_int($alias)) {
            $n[$alias] = $sender;
        } else {
            $n[$alias] = $sender;
        }
    }
    take($n);
}
