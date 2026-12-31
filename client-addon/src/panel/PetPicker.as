package
{
    import flash.display.Sprite;
    import flash.events.MouseEvent;

    public class PetPicker extends Sprite
    {
        private static const ROWS:int = 7;
        private static const ROW:int = 24;
        private static const WIDTH:int = 340;
        private static const ACCENTS:Array = ["a:àáạảãâầấậẩẫăằắặẳẵ", "e:èéẹẻẽêềếệểễ", "i:ìíịỉĩ", "o:òóọỏõôồốộổỗơờớợởỡ", "u:ùúụủũưừứựửữ", "y:ỳýỵỷỹ", "d:đ"];

        private var entries:Array = [];
        private var page:int;
        private var onPick:Function;

        public function PetPicker(pick:Function)
        {
            onPick = pick;
            visible = false;
        }

        public static function fold(text:String):String
        {
            var result:String = "";
            var lower:String = text.toLowerCase();
            for (var i:int = 0; i < lower.length; i++)
            {
                var letter:String = lower.charAt(i);
                for each (var group:String in ACCENTS)
                {
                    if (group.indexOf(letter, 2) >= 0)
                    {
                        letter = group.charAt(0);
                        break;
                    }
                }
                result += letter;
            }
            return result;
        }

        public function show(list:Array, query:String, empty:String):void
        {
            var needle:String = fold(query);
            entries = [];
            for each (var entry:Object in list)
            {
                if (fold(entry.name).indexOf(needle) >= 0)
                {
                    entries.push(entry);
                }
            }
            page = 0;
            visible = true;
            draw(empty);
        }

        private function draw(empty:String):void
        {
            while (numChildren > 0)
            {
                removeChildAt(0);
            }
            graphics.clear();
            graphics.lineStyle(1, 0x6FE3E3);
            graphics.beginFill(0x092A33);
            graphics.drawRect(0, 0, WIDTH, ROWS * ROW + 34);
            graphics.endFill();
            if (entries.length == 0)
            {
                addChild(Widgets.label(empty, 8, 8, WIDTH - 16, 60));
            }
            for (var i:int = 0; i < ROWS && page * ROWS + i < entries.length; i++)
            {
                var entry:Object = entries[page * ROWS + i];
                var text:String = entry.name + " - cấp " + entry.level + ", " + entry.mapName + (entry.count ? " (cần " + entry.count + ")" : "");
                var row:Sprite = Widgets.button(text, WIDTH - 8, 4, 2 + i * ROW, onRow);
                row.name = String(page * ROWS + i);
                addChild(row);
            }
            addChild(Widgets.button("<", 40, 4, ROWS * ROW + 6, onPrevious));
            addChild(Widgets.button(">", 40, 50, ROWS * ROW + 6, onNext));
            var pages:int = Math.max(1, Math.ceil(entries.length / ROWS));
            addChild(Widgets.label("Trang " + (page + 1) + "/" + pages, 100, ROWS * ROW + 9, 100, 20));
            addChild(Widgets.button("Đóng", 60, WIDTH - 66, ROWS * ROW + 6, onClose));
        }

        private function onRow(event:MouseEvent):void
        {
            visible = false;
            onPick(entries[int(Sprite(event.currentTarget).name)]);
        }

        private function onPrevious(event:MouseEvent):void
        {
            if (page > 0)
            {
                page--;
                draw("");
            }
        }

        private function onNext(event:MouseEvent):void
        {
            if ((page + 1) * ROWS < entries.length)
            {
                page++;
                draw("");
            }
        }

        private function onClose(event:MouseEvent):void
        {
            visible = false;
        }
    }
}
