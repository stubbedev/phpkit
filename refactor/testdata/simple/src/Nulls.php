<?php

declare(strict_types=1);

namespace App;

class Nulls
{
    public ?string $name = null;

    public ?Nulls $next = null;

    public int $late;

    public readonly int $fixed;

    /** @var string|null */
    public $untyped;

    /** @var list<string> */
    public static array $log = [];

    public ?int $hooked = null {
        get {
            self::$log[] = 'hook';

            return $this->hooked;
        }
    }

    public function __construct()
    {
        $this->fixed = 1;
    }

    /**
     * @return list<mixed>
     */
    public function all(): array
    {
        $other = new self();
        $other->name = 'other';
        $other->next = $this;
        $magic = new Magic();

        return [
            $this->chosen(null, []), $this->chosen('x', ['k' => 'v', 'n' => null]), $this->kept($other, $magic, new \ArrayObject(['k' => null])),
            $this->filled(null, []), $this->filled('x', ['k' => 'v']), $this->fills($magic), $this->shortened(0, 'a'), $this->shortened(2, ''), $this->longer(null), $this->longer($other),
            $this->name, $this->late, $this->untyped, self::$log, $magic->log,
        ];
    }

    /**
     * @param array<string, ?string> $map
     *
     * @return list<mixed>
     */
    private function chosen(?string $a, array $map): array
    {
        return [
            isset($a) ? $a : 'none',
            !isset($a) ? 'none' : $a,
            $a !== null ? $a : 'none',
            null === $a ? ($map ? 1 : 2) : $a,
            $a === null ? $map && $a : $a,
            isset($map['k']) ? $map['k'] : 'none',
            isset($map['n']) ? $map['k'] : 'other',
            isset($this->late) ? $this->late : -1,
            isset($this->name) ? $this->name : 'nameless',
            $a == null ? 'loose' : $a,
            isset($a) /* why */ ? $a : 'none',
        ];
    }

    /**
     * @param \ArrayObject<string, mixed> $items
     *
     * @return list<mixed>
     */
    private function kept(self $other, Magic $magic, \ArrayObject $items): array
    {
        return [
            isset($magic->a) ? $magic->a : 'none',
            isset($magic['a']) ? $magic['a'] : 'none',
            isset($items['k']) ? $items['k'] : 'none',
            isset($other->hooked) ? $other->hooked : 'none',
            $other->hooked ? $other->hooked : 'none',
            isset($other->next->name) ? $other->next->name : 'none',
        ];
    }

    /**
     * @param array<string, ?string> $map
     *
     * @return list<mixed>
     */
    private function filled(?string $a, array $map): array
    {
        if (!isset($map['k'])) {
            $map['k'] = 'new';
        }
        $b = $a;
        if ($b === null) {
            $b = 'set';
        }
        $a = $a ?? 'again';
        if (!isset($map['lines'])) {
            $map['lines'] = implode(',', [
                'one',
                'two',
            ]);
        }
        if (!isset($map['text'])) {
            $map['text'] = 'one
                two';
        }
        $map['m'] = $map['m'] ?? $a;
        if (!isset($this->name)) {
            $this->name = 'named';
        }
        if (!isset($this->late)) {
            $this->late = 7;
        }
        $this->untyped = isset($this->untyped) ? $this->untyped : 'typed';

        return [$map, $a, $b];
    }

    /**
     * @return list<mixed>
     */
    private function fills(Magic $magic): array
    {
        if (!isset($magic->b)) {
            $magic->b = 1;
        }
        if (!isset($magic['b'])) {
            $magic['b'] = 1;
        }
        $magic['c'] = $magic['c'] ?? 2;
        try {
            $this->fixed = $this->fixed ?? 3;
        } catch (\Error $e) {
            return [$e->getMessage()];
        }

        return [];
    }

    /**
     * @return list<mixed>
     */
    private function shortened(int $n, string $text): array
    {
        $calls = 0;
        $next = static function () use (&$calls): int {
            return ++$calls;
        };

        return [
            $n ? $n : 'zero', $text ? $text : 'empty', $next() ? $next() : 0, $this->name ? $this->name : 'nameless', ($n ? $n : 1) + 1, $n ? $text : $n, $calls,
        ];
    }

    /**
     * @return list<mixed>
     */
    private function longer(?self $other): array
    {
        if ($other !== null) {
            $other->touch('if');
        }
        if ($other !== null) {
            $other->touch('else');
        } else {
            self::$log[] = 'none';
        }
        if ($other) {
            $other->touch('loose');
        }

        return [
            $other !== null ? $other->name : null,
            $other === null ? null : $other->next->touch($other->name)->name,
            $other !== null ? ($other->next)->name : null,
            $other !== null ? $other->name : 'none',
            $other !== null ? [$other->name] : null,
            $other === null ? null : $other->touch('call')->next?->name,
            $other !== null ? $this->name : null,
        ];
    }

    public function touch(?string $with): self
    {
        self::$log[] = $with;

        return $this;
    }
}
