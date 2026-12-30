<?php

namespace App;

final class Ends
{
    public function always(bool $left): void
    {
        if ($left) {
            return;
        }

        $this->fails();
    }

    public function either(bool $left): void
    {
        if ($left) {
            $this->fails();
        } else {
            $this->fails();
        }
    }

    public function sometimes(bool $left): void
    {
        if ($left) {
            $this->fails();
        }
    }

    public function after(): void
    {
        $this->fails();
        echo 'one',
            'two';
    }

    public function shared(): void { $this->fails(); }

    public function tagged(): void
    {
        $this->saysNever();
    }

    public function inside(): \Closure
    {
        return function (): void {
            $this->fails();
        };
    }

    public function checked(string $name): string
    {
        if (!is_string($name)) {
            return 'none';
        }

        return $name;
    }

    private function fails(): never
    {
        throw new \RuntimeException('used up');
    }

    /** @return never */
    private function saysNever()
    {
        throw new \RuntimeException('used up');
    }
}

trait Failing
{
    public function always(): void
    {
        exit(1);
        echo 'after';
    }
}
