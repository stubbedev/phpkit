<?php

namespace yii\db;

class ActiveRecord
{
    public function hasMany(string $class, array $link): object
    {
        return $this;
    }
}
