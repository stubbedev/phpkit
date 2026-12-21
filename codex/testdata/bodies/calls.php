<?php

namespace Bodies;

class Context
{
    private int $count = 0;

    public function run(array $items): void
    {
        $this->direct();
        array_map(function (int $item): void {
            $this->setCount($item);
            $this->count = $item;
            self::note();
            array_map(fn (int $nested) => $this->setNested($nested), []);
        }, $items);
        array_map(fn (int $item) => $this->setCount($item), $items);
        array_map(fn (Context $other) => $other->foreign(), []);
        array_map(function (string $name): void {
            $this->$name();
            new class {
                public function inner(): void
                {
                    $this->innerCall();
                }
            };
        }, []);
    }

    public function plain(): void
    {
        $this->direct();
    }
}
