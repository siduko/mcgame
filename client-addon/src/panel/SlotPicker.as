package
{
    import flash.display.DisplayObject;
    import flash.display.Sprite;
    import flash.display.Stage;
    import flash.events.MouseEvent;
    import flash.system.ApplicationDomain;
    import flash.utils.getQualifiedClassName;

    public class SlotPicker
    {
        private static const ROWS:int = 7;
        private static const ROW:int = 26;
        private static const WIDTH:int = 280;

        private var core:Object;
        private var predef:Object;
        private var stage:Stage;
        private var list:Sprite = new Sprite();
        private var entries:Array;
        private var slot:Object;
        private var panel:Object;
        private var heading:String;
        private var page:int;

        public function SlotPicker(gameCore:Object, gameDomain:ApplicationDomain, gameStage:Stage)
        {
            core = gameCore;
            stage = gameStage;
            predef = gameDomain.getDefinition("com.qeedoo.game.predef.GamePredef");
            stage.addEventListener(MouseEvent.CLICK, onStageClick, true);
        }

        public function dispose():void
        {
            stage.removeEventListener(MouseEvent.CLICK, onStageClick, true);
            close();
        }

        private function onStageClick(event:MouseEvent):void
        {
            var target:DisplayObject = event.target as DisplayObject;
            if (target == null || list.contains(target))
            {
                return;
            }
            var path:Array = [];
            for (var node:DisplayObject = target; node != null; node = node.parent)
            {
                path.push(node);
                if (getQualifiedClassName(node).indexOf("PetFuncPanel") < 0)
                {
                    continue;
                }
                var owner:Object = node;
                if (path.indexOf(owner.bookPet) >= 0 && !owner.bookPet.slotData)
                {
                    open(owner, owner.bookPet, "Chọn pet", pets());
                }
                else if (path.indexOf(owner.bookItem) >= 0 && !owner.bookItem.slotData)
                {
                    open(owner, owner.bookItem, "Chọn sách kỹ năng", books());
                }
                return;
            }
            close();
        }

        private function pets():Array
        {
            var found:Array = [];
            for each (var pet:Object in core.player.petList)
            {
                if (pet)
                {
                    found.push({text: pet.petName + " - cấp " + pet.level, data: pet, type: predef.TBL_PET, giid: pet.id, stack: 1});
                }
            }
            found.sortOn("giid", Array.NUMERIC);
            return found;
        }

        private function books():Array
        {
            var found:Array = [];
            var last:int = predef.SLOT_SID_BAG[core.player.bagSlotNum];
            for each (var item:Object in core.data.sList)
            {
                if (!item || item.sid <= predef.SLOT_SID_BAG[0] || item.sid > last || item.type == null)
                {
                    continue;
                }
                var template:Object = core.getTemplateData(item.type, item.itemId);
                if (template && item.type == predef.TBL_ITEM_INSTANCE && template.type == predef.ITEM_TYPE_CREBOOK)
                {
                    found.push({text: template.name + " (x" + item.stackNum + ")", data: item, type: item.type, giid: item.itemId, stack: item.stackNum});
                }
            }
            return found;
        }

        private function open(owner:Object, chosen:Object, title:String, choices:Array):void
        {
            panel = owner;
            slot = chosen;
            heading = title;
            entries = choices;
            page = 0;
            list.x = Math.max(0, Math.min(stage.mouseX + 24, stage.stageWidth - WIDTH - 4));
            list.y = Math.max(0, Math.min(stage.mouseY - 20, stage.stageHeight - ROWS * ROW - 66));
            stage.addChild(list);
            draw();
        }

        private function draw():void
        {
            while (list.numChildren > 0)
            {
                list.removeChildAt(0);
            }
            list.graphics.clear();
            list.graphics.lineStyle(2, 0x6FE3E3);
            list.graphics.beginFill(0x0E3A45, 0.97);
            list.graphics.drawRoundRect(0, 0, WIDTH, ROWS * ROW + 62, 10);
            list.graphics.endFill();
            list.addChild(Widgets.label(heading, 10, 6, WIDTH - 20, 20, 0xFFE27A, 13));
            if (entries.length == 0)
            {
                list.addChild(Widgets.label("Không có món nào phù hợp trong túi.", 10, 34, WIDTH - 20, 40));
            }
            for (var i:int = 0; i < ROWS && page * ROWS + i < entries.length; i++)
            {
                var row:Sprite = Widgets.button(entries[page * ROWS + i].text, WIDTH - 12, 6, 28 + i * ROW, onPick);
                row.name = String(page * ROWS + i);
                list.addChild(row);
            }
            var bottom:int = ROWS * ROW + 32;
            list.addChild(Widgets.button("<", 40, 6, bottom, onPrevious));
            list.addChild(Widgets.button(">", 40, 52, bottom, onNext));
            list.addChild(Widgets.label("Trang " + (page + 1) + "/" + Math.max(1, Math.ceil(entries.length / ROWS)), 100, bottom + 3, 100, 20));
            list.addChild(Widgets.button("Đóng", 60, WIDTH - 66, bottom, onClose));
        }

        private function onPick(event:MouseEvent):void
        {
            var entry:Object = entries[int(Sprite(event.currentTarget).name)];
            if (panel.stage != null)
            {
                slot.slotData = entry.data;
                slot.type = entry.type;
                slot.giid = entry.giid;
                slot.stackNum = entry.stack;
            }
            close();
        }

        private function onPrevious(event:MouseEvent):void
        {
            if (page > 0)
            {
                page--;
                draw();
            }
        }

        private function onNext(event:MouseEvent):void
        {
            if ((page + 1) * ROWS < entries.length)
            {
                page++;
                draw();
            }
        }

        private function onClose(event:MouseEvent):void
        {
            close();
        }

        private function close():void
        {
            if (list.parent != null)
            {
                list.parent.removeChild(list);
            }
        }
    }
}
