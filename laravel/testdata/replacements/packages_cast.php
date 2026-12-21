<?php return array (
  'shelved/kit' => 
  array (
    'providers' => 'Shelved\\KitProvider',
    'aliases' => 'Shelved\\Kit',
  ),
  'shelved/list' => 
  array (
    'providers' => 
    array (
      0 => 'Shelved\\ListProvider',
    ),
    'aliases' => 
    array (
      0 => 'Shelved\\Listed',
      'Named' => 'Shelved\\Named',
    ),
  ),
);
