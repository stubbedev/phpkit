<?php

namespace app\models;

use yii\db\ActiveRecord;

class Order extends ActiveRecord
{
    public function rules()
    {
        return [['number', 'validateNumber']];
    }

    public function validateNumber($attribute): void
    {
    }

    public function getTitle(): string
    {
        return '';
    }

    public function getCustomer(): object
    {
        return new \stdClass();
    }

    public function beforeSave($insert)
    {
        return true;
    }
}
