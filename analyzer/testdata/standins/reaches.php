<?php

namespace StandIns;

trait Reaches
{
    public function reaches(): int
    {
        return $this->unseen(1) . $this->unseen;
    }
}
