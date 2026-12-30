<?php

namespace yii\base {
    class BaseObject { public function __get($name) { return null; } public function __set($name, $value) {} }
    class Component extends BaseObject { public function on($name, $handler, $data = null, $append = true) {} public function trigger($name, $event = null) {} }
    class Controller extends Component {}
    class Behavior extends BaseObject { public function events() { return []; } }
    class Model extends Component { public function rules() { return []; } }
}
namespace yii\web { class Controller extends \yii\base\Controller {} }
namespace yii\console { class Controller extends \yii\base\Controller {} }
namespace yii\db {
    interface ActiveQueryInterface { public function with(...$with); }
    class BaseActiveRecord extends \yii\base\Model { public static function find(): ActiveQueryInterface { throw new \Exception(); } public function beforeSave($insert) { return true; } }
    class ActiveRecord extends BaseActiveRecord {}
}
