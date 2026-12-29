<?php

namespace NativeInFacts;

final class Counter
{
    private static int $depth = 0;
    private int $held = 0;
    /** @var non-empty-string */
    private string $name = 'a';
    /** @var int */
    private $loose = 0;

    public function counted(bool $b): void
    {
        if ($b) {
            self::$depth++;
        }
        if ($b) {
            echo self::$depth;
        }
    }

    public function assigned(bool $b): void
    {
        if ($b) {
            $this->held = rand(0, 9);
        }
        if ($b) {
            echo $this->held;
        }
    }

    /** @param positive-int $given */
    public function documented(bool $b, $given): void
    {
        if ($b) {
            $this->held = $given;
            $this->loose = $given;
        }
        if ($b) {
            echo $this->held, $this->loose;
        }
    }

    /** @param int $given */
    public function onOneWay(bool $b, bool $c, $given): void
    {
        if ($b) {
            $this->loose = $c ? 1 : $given;
        } else {
            $this->loose = 2;
        }
        if ($b) {
            echo $this->loose;
        }
        if (!$b) {
            echo $this->loose;
        }
    }

    public function writtenSince(bool $b): void
    {
        if ($b) {
            $this->held = 3;
        }
        $this->held = strlen($this->name);
        if ($b) {
            echo $this->held;
        }
    }

    /** @param list<int> $given */
    public function inLoop(array $given, bool $b): void
    {
        foreach ($given as $i) {
            if ($b) {
                $this->held = $i;
            }
            if ($b) {
                echo $this->held;
            }
        }
    }
}
