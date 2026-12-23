<?php

namespace App\Model\Behavior;

use Cake\ORM\Behavior;

class SluggableBehavior extends Behavior
{
    public function slug(string $text): string
    {
        return strtolower($text);
    }
}
