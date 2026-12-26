<?php

namespace Inspect\ConvertedProperties;

final class Text
{
    private ?string $text = null;
    private ?float $number = null;
    private int $integer = 0;
    private bool $truth = false;
    private int|string $either = 0;

    public function __toString(): string
    {
        return 'a';
    }

    public function stored(int $count, float $size, string $given): void
    {
        $this->text = new self();
        echo $this->text;
        $this->text = $count;
        echo $this->text;
        $this->number = 1;
        echo $this->number;
        $this->number = $count;
        echo $this->number;
        $this->integer = '5';
        echo $this->integer;
        $this->integer = true;
        echo $this->integer;
        $this->truth = $given;
        echo $this->truth;
        $this->either = $size;
        echo $this->either;
        $this->either = 'a';
        echo $this->either;
        $this->either = [];
        echo $this->either;
    }
}
