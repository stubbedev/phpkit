<?php

namespace App\Model\Table;

use Cake\ORM\Table;

class RemarksTable extends Table
{
    public function initialize(array $config): void
    {
        $this->belongsTo('Articles');
    }
}
