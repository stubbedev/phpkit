<?php

namespace Nativeoverdocmethod;
trait Resolves {
    protected function resolve(?self $date): self { return $date ?? $this; }
}
/** @method static resolve($date) */
trait Compares {
    /** @return static */
    public function min(?self $date) { return $this->resolve($date); }
    public function closest(?self $date): self { return $this->resolve($date); }
    public function same(mixed $date): bool { return $this->resolve($date) === $this; }
}
class Moment { use Resolves; use Compares; }
