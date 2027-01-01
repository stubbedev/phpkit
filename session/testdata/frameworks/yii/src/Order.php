<?php

namespace app;

use yii\db\ActiveRecord;

final class Order extends ActiveRecord
{
    public function behaviors(): array
    {
        return [Stamped::class];
    }

    public static function find(): object
    {
        return new OrderQuery();
    }

    public function getLines(): object
    {
        return $this->hasMany(Line::class, ['order' => 'id']);
    }

    public function shown(): string
    {
        return 'orders';
    }
}
