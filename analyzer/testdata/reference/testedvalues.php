<?php

namespace TestedValues;

class Tested
{
    const NAME = 'strlen';
    const NONE = 'no_such_fn';
    const LIST = [1];
    public ?string $p = null;
    public static function mk(): int { return 1; }
    public function constant(): bool { return is_callable(self::NAME); }
    public function assigned(): bool { $q = is_callable(self::NAME); return $q; }
    public function lateConstant(): bool { return is_callable(static::NAME); }
    public function constantOfThis(): bool { return is_callable($this::NAME); }
    public function throughCall(self $o): bool { return is_string($o->me()->p); }
    public function me(): self { return $this; }
    public function coalesced(): bool { return is_string($this->me()->p ?? 'a'); }
    public function chosen(bool $b): bool { return is_string($b ? 'a' : 'b'); }
    public function mayBeEither(bool $b): bool { return is_string($b ? 'a' : 1); }
    public function magic(): bool { return is_string(__CLASS__); }
    public function interpolated(): bool { return is_string("a$this->p"); }
    public function cast(): bool { return is_array((array) $this->p); }
    public function objectPair(): bool { return is_callable([$this, 'mk']); }
    public function newPair(): bool { return is_callable([new self(), 'mk']); }
    public function bitwise(int $a): bool { return is_int($a | 1); }
    public function nothing(): bool { return is_null(null); }
    public function iterable(): bool { return is_iterable([1]); }
    public function countable(): bool { return is_countable(self::LIST); }
    public function cloned(object $o): bool { return is_object(clone $o); }
    public function concatenated(): bool { return is_string(\DIRECTORY_SEPARATOR . 'a'); }
    public function called(): bool { return is_string($this->text()) || is_callable($this->text()); }
    public function text(): string { return (string) $this->p; }
    public function absent(): bool { return is_callable(self::NONE); }
}
