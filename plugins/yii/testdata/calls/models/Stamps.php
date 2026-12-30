<?php

namespace app\models;

use yii\base\Behavior;

final class Stamps extends Behavior
{
    public function events()
    {
        return ['beforeInsert' => 'stamp'];
    }

    public function stamp(): void
    {
    }
}
