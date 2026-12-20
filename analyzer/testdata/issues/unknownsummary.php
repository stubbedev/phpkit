<?php

namespace UnknownSummary;

final class Dynamic
{
    private ?string $value = null;

    public function foo(): void
    {
    }

    private function dynamicCall(string $method): string
    {
        $this->value = 'x';
        $this->$method();
        return $method;
    }

    public function afterDynamicCall(): int
    {
        $this->dynamicCall('foo');
        return strlen($this->value);
    }

    private function dynamicVoid(string $method): void
    {
        $this->value = 'x';
        $this->$method();
    }

    public function afterDynamicVoid(): int
    {
        $this->dynamicVoid('foo');
        return strlen($this->value);
    }

    public function keptAfterDynamicCall(): int
    {
        if ($this->value === null) {
            return 0;
        }
        $this->dynamicCall('foo');
        return strlen($this->value);
    }

    /** @param class-string<self> $class */
    private function classCall(string $class): string
    {
        $this->value = 'x';
        $class::create();
        return $class;
    }

    public static function create(): void
    {
    }

    public function afterClassCall(): int
    {
        $this->classCall(self::class);
        return strlen($this->value);
    }

    private function included(string $file): string
    {
        $this->value = 'x';
        include $file;
        return $file;
    }

    public function afterInclude(): int
    {
        $this->included('file.php');
        return strlen($this->value);
    }

    private function byRefClosure(): \Closure
    {
        $this->value = 'x';
        return function &(): ?string {
            return $this->value;
        };
    }

    public function afterByRefClosure(): int
    {
        $this->byRefClosure();
        return strlen($this->value);
    }
}
