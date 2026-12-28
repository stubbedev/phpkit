<?php

namespace NamelessCalls;

class Lexer
{
    public int $n = 1;

    /** @var string */
    private $value = '';

    public function step(string $name): void
    {
        $this->n = 5;
        $this->value = 'a';
        $this->{$name}();
        if ($this->n === 5) {
            echo $this->value;
        }
        if ($this->value === 'a') {
            echo 1;
        }
    }

    public function other(Lexer $o, bool $first): void
    {
        $name = $first ? 'one' : 'two';
        $o->n = 5;
        $o->$name();
        if ($o->n === 5) {
            echo 1;
        }
    }

    public function kept(Lexer $o, string $name): void
    {
        $o->n = 5;
        $later = $o->$name(...);
        if ($o->n === 5) {
            $later();
        }
    }

    public function one(): void
    {
        $this->n = 2;
        $this->value = 'b';
    }

    public function two(): void
    {
        $this->n = 3;
    }
}
