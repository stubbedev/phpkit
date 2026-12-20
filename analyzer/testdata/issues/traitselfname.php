<?php

namespace TraitSelfName;

trait Helps
{
    public function go(): void
    {
        Helps::helper();
    }

    public function goSelf(): void
    {
        self::helper();
    }

    public static function helper(): void
    {
    }
}

class Base
{
}

final class User extends Base
{
    use Helps;

    public ?string $name = null;

    private ?string $secret = null;

    public function run(): int
    {
        if ($this->name === null || $this->secret === null) {
            return 0;
        }
        $this->go();
        return strlen($this->name) + strlen($this->secret);
    }

    public function runSelf(): int
    {
        if ($this->name === null || $this->secret === null) {
            return 0;
        }
        $this->goSelf();
        return strlen($this->name) + strlen($this->secret);
    }
}
