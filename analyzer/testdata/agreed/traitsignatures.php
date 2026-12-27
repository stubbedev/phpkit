<?php
namespace Agreed\TraitSignatures;
trait Making {
    public static function __set_state(array $array): static { return new static(); }
    #[\ReturnTypeWillChange]
    public static function createFromTimestamp(float|int|string $timestamp, ?\DateTimeZone $z = null): static { return new static(); }
    #[\ReturnTypeWillChange]
    public static function createFromFormat($format, $time, $timezone = null): ?static { return new static(); }
    public static function likes(self $x): self { return $x; }
}
class M extends \DateTime { use Making; }
class I extends \DateTimeImmutable { use Making; }
class P { public static function likes(P $x): P { return $x; } public static function other(): P { return new P; } }
class Q extends P { use Making; public static function other(): ?static { return null; } }
trait Wrong { public static function other(): self|int { return 1; } }
class W extends P { use Wrong; }
class Own extends P { public static function likes(self $x): self { return $x; } }
