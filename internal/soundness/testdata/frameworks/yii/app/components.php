<?php

namespace App;

use yii\base\Behavior;
use yii\base\Component;

interface Gateway
{
    public function charge(int $cents): bool;
}

class Payments extends Component implements Gateway
{
    public string $currency = 'USD';

    public function charge(int $cents): bool
    {
        return $cents > 0;
    }

    public function getBalance(): int
    {
        return 7;
    }
}

class Hidden extends Behavior
{
    public string $attribute = 'hidden';

    public function hide(bool $force = false): bool
    {
        return !$force;
    }

    public function getIsHidden(): bool
    {
        return false;
    }

    public function owned(): ?Component
    {
        return $this->owner;
    }
}
