<?php

namespace App\Entities;

use CodeIgniter\Entity\Entity;

class Article extends Entity
{
    protected $datamap = ['heading' => 'title'];
    protected $dates = ['created_at', 'printed_at'];
    protected $casts = ['published' => 'boolean', 'rating' => '?float', 'options' => 'json', 'flags' => 'json-array', 'labels' => 'csv', 'website' => 'uri'];

    public function getUpper(): string
    {
        return strtoupper($this->title);
    }
}
