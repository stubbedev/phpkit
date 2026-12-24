<?php

namespace App\Properties;

class Unset_
{
    public int $count;
    /** @var string */
    public $name;
    /** @var string|null */
    public $title;
    public $untyped;
    public int $preset = 1;
    public static int $shared;
}

abstract class Base
{
    protected string $path;

    abstract public function build(): void;
}

final class Derived extends Base
{
    private int $set;
    private int $built;
    private int $forgotten;

    public function __construct(bool $flag)
    {
        echo $this->set;
        if ($flag) {
            $this->set = 1;
        } else {
            $this->set = 2;
        }
        echo $this->set;
        $this->build();
    }

    #[\Override]
    public function build(): void
    {
        $this->built = 1;
        echo $this->built, $this->forgotten;
    }
}

final class Lazy
{
    private string $text;
    private ?string $cache;
    private string $held = '';

    public function __construct()
    {
        unset($this->text);
        $this->cache = null;
    }

    public function text(): string
    {
        if (isset($this->text)) {
            return $this->text;
        }
        return $this->cache ?? $this->held;
    }
}

class DynamicStatic
{
    /** @var array<string, int> */
    private static array $a = [];
    /** @var array<string, int> */
    private static array $b = [];

    public function one(string $key): void
    {
        $name = 'a';
        echo self::${$name}[$key];
        self::${$name}[$key] = 1;
    }

    public function either(string $key): void
    {
        foreach (['a', 'b'] as $name) {
            echo self::${$name}[$key];
            self::${$name}[$key] = 1;
        }
    }

    public function any(string $key, string $name): void
    {
        echo isset(self::${$name}[$key]) ? self::${$name}[$key] : self::${$name}[$key]['q'];
        self::${$name}[$key] = 1;
    }
}
