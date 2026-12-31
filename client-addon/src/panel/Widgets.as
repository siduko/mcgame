package
{
    import flash.display.Sprite;
    import flash.events.MouseEvent;
    import flash.text.TextField;
    import flash.text.TextFieldType;
    import flash.text.TextFormat;

    public class Widgets
    {
        public static function label(text:String, x:int, y:int, width:int, height:int, color:uint = 0xFFFFFF, size:int = 12):TextField
        {
            var field:TextField = new TextField();
            field.defaultTextFormat = new TextFormat("Arial", size, color);
            field.x = x;
            field.y = y;
            field.width = width;
            field.height = height;
            field.wordWrap = true;
            field.selectable = false;
            field.mouseEnabled = false;
            field.text = text;
            return field;
        }

        public static function input(text:String, x:int, y:int, width:int, restrict:String, maxChars:int):TextField
        {
            var field:TextField = label(text, x, y, width, 20, 0x000000);
            field.type = TextFieldType.INPUT;
            field.wordWrap = false;
            field.selectable = true;
            field.mouseEnabled = true;
            field.background = true;
            field.backgroundColor = 0xFFFFFF;
            field.restrict = restrict;
            field.maxChars = maxChars;
            return field;
        }

        public static function button(text:String, width:int, x:int, y:int, onClick:Function):Sprite
        {
            var shape:Sprite = new Sprite();
            shape.graphics.lineStyle(1, 0x8FF5F5);
            shape.graphics.beginFill(0x1F8F99);
            shape.graphics.drawRoundRect(0, 0, width, 24, 8);
            shape.graphics.endFill();
            var caption:TextField = label(text, 0, 3, width, 20);
            var format:TextFormat = new TextFormat("Arial", 12, 0xFFFFFF, true);
            format.align = "center";
            caption.setTextFormat(format);
            shape.addChild(caption);
            shape.x = x;
            shape.y = y;
            shape.buttonMode = true;
            shape.mouseChildren = false;
            shape.addEventListener(MouseEvent.CLICK, onClick);
            return shape;
        }

        public static function checkbox(text:String, y:int, checked:Boolean):Sprite
        {
            var box:Sprite = new Sprite();
            var tick:Sprite = new Sprite();
            tick.graphics.lineStyle(3, 0x1F8F99);
            tick.graphics.moveTo(3, 8);
            tick.graphics.lineTo(7, 12);
            tick.graphics.lineTo(13, 3);
            tick.visible = checked;
            box.graphics.beginFill(0xFFFFFF);
            box.graphics.drawRect(0, 0, 16, 16);
            box.graphics.endFill();
            box.addChild(tick);
            box.addChild(label(text, 24, -1, 310, 20));
            box.x = 12;
            box.y = y;
            box.buttonMode = true;
            box.mouseChildren = false;
            box.addEventListener(MouseEvent.CLICK, toggle);
            return box;
        }

        public static function isChecked(box:Sprite):Boolean
        {
            return box.getChildAt(0).visible;
        }

        private static function toggle(event:MouseEvent):void
        {
            var tick:Object = Sprite(event.currentTarget).getChildAt(0);
            tick.visible = !tick.visible;
        }
    }
}
