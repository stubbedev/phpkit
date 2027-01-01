<?php

namespace Zoo;

class Annex extends Shelter
{
    public function size(int $of = 2): int { return $of; }
}
