<?php

namespace Strictest;

abstract class UnknownConditions
{
    /** @var UndeclaredClient|null */
    private $client;

    /** @var callable(string): (int|null) */
    private $counts;

    /** @var array<string, int> */
    private array $known = [];

    /** @return UndeclaredClient */
    abstract protected function connect();

    abstract protected function loose();

    /**
     * @param UndeclaredClient $given
     * @param mixed $explicit
     */
    public function conditions($given, $explicit, $implicit, callable $called, string $class): int
    {
        $result = $given->send();
        if ($result) {
            return 1;
        }
        if ($given->ready) {
            return 2;
        }
        $first = null;
        foreach ([1, 2] as $_) {
            $first = $first ? 1 : $given->next();
        }
        if ($this->connect()->open()) {
            return 3;
        }
        if ($class::make($explicit)) {
            return 4;
        }
        if ($implicit->loaded()) {
            return 5;
        }
        if ($implicit) {
            return 6;
        }
        if ($explicit) {
            return 7;
        }
        if ($this->loose()) {
            return 8;
        }
        if ($called($explicit)) {
            return 9;
        }
        if (($this->counts)('a')) {
            return 10;
        }
        if ($this->missing()) {
            return 11;
        }
        if ($this->undeclared) {
            return 12;
        }
        return $this->known['a'] ? 13 : 14;
    }

    /**
     * @param (callable(string): int)|(\Closure(string): string) $either
     * @param (callable(string): int)|\Closure $loose
     */
    public function unions($either, $loose): int
    {
        if ($either('a')) {
            return 1;
        }
        return $loose('a') ? 2 : 3;
    }
}
