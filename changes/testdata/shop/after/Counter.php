<?php
namespace App;

trait Counter
{
    public function moved(): int
    {
        return $this->count * 17;
    }
}
