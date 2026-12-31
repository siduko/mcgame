package
{
    import flash.display.Sprite;
    import flash.events.Event;
    import flash.events.MouseEvent;
    import flash.net.Responder;
    import flash.text.TextField;

    public class CatchPage extends Sprite
    {
        private var core:Object;
        private var catcher:PetCatcher;
        private var species:TextField = Widgets.input("", 90, 92, 250, null, 60);
        private var amount:TextField = Widgets.input("5", 130, 150, 50, "0-9", 2);
        private var tries:TextField = Widgets.input("8", 130, 176, 50, "0-9", 2);
        private var minHp:TextField = Widgets.input("40", 130, 202, 50, "0-9", 2);
        private var roam:Sprite = Widgets.checkbox("Tự đi qua lại trên bản đồ để tìm", 228, true);
        private var teleport:Sprite = Widgets.checkbox("Tự dịch chuyển tới bản đồ có pet (3 Vàng/lần)", 250, false);
        private var message:TextField = Widgets.label("Chưa chạy.", 10, 306, 340, 40, 0x7CFF7C);
        private var picker:PetPicker;
        private var picked:Object;

        public var onBegin:Function;

        public function CatchPage(gameCore:Object, petCatcher:PetCatcher)
        {
            core = gameCore;
            catcher = petCatcher;
            catcher.onStatus = showStatus;
            picker = new PetPicker(onPick);
            picker.x = 10;
            picker.y = 146;
            addChild(Widgets.label("Gặp pet cần tìm thì bắt, pet của bạn thủ. Quái khác thì đánh.", 10, 38, 340, 40, 0xDDF6F6));
            addChild(Widgets.label("Tên pet", 10, 92, 80, 20));
            addChild(species);
            species.addEventListener(Event.CHANGE, onType);
            addChild(Widgets.button("Từ nhiệm vụ", 110, 90, 118, onNeeds));
            addChild(Widgets.button("Danh sách", 110, 210, 118, onList));
            addChild(Widgets.label("Số con cần bắt", 10, 150, 110, 20));
            addChild(amount);
            addChild(Widgets.label("Số lần thử/trận", 10, 176, 110, 20));
            addChild(tries);
            addChild(Widgets.label("Dừng khi HP < (%)", 10, 202, 115, 20));
            addChild(minHp);
            addChild(roam);
            addChild(teleport);
            addChild(Widgets.button("Bắt đầu", 90, 70, 276, onStart));
            addChild(Widgets.button("Dừng", 90, 200, 276, onHalt));
            addChild(message);
            addChild(picker);
        }

        private function load(done:Function):void
        {
            core.remote.call("autoPetList", new Responder(done, onFault));
        }

        private function onFault(info:Object):void
        {
            showStatus("Server báo lỗi khi lấy danh sách pet.");
        }

        private function onNeeds(event:MouseEvent):void
        {
            load(function (reply:Object):void
            {
                picker.show(reply.needs, "", noNeeds(reply.blocked));
            });
        }

        private function noNeeds(blocked:Array):String
        {
            if (blocked && blocked.length > 0)
            {
                return "Nhiệm vụ cần " + blocked[0].count + " " + blocked[0].name + ", nhưng pet này không bắt được ngoài bản đồ. Hãy đọc mô tả nhiệm vụ.";
            }
            return "Không có nhiệm vụ nào đã nhận đang cần bắt pet. Hãy gõ tên hoặc chọn từ Danh sách.";
        }

        private function onList(event:MouseEvent):void
        {
            load(function (reply:Object):void
            {
                picker.show(reply.pets, "", "Không có pet nào.");
            });
        }

        private function onType(event:Event):void
        {
            picked = null;
            load(function (reply:Object):void
            {
                picker.show(reply.pets, species.text, "Không thấy pet nào tên như vậy.");
            });
        }

        private function onPick(entry:Object):void
        {
            picked = entry;
            species.text = entry.name;
            if (entry.count)
            {
                amount.text = String(entry.count);
            }
            showStatus("Đã chọn " + entry.name + " ở " + entry.mapName + ".");
        }

        private function onStart(event:MouseEvent):void
        {
            if (onBegin != null)
            {
                onBegin();
            }
            picker.visible = false;
            catcher.species = species.text;
            catcher.picked = picked;
            catcher.amount = int(amount.text);
            catcher.triesPerBattle = int(tries.text);
            catcher.minHpPercent = int(minHp.text);
            catcher.roam = Widgets.isChecked(roam);
            catcher.autoTeleport = Widgets.isChecked(teleport);
            catcher.start();
        }

        private function onHalt(event:MouseEvent):void
        {
            catcher.stop();
        }

        private function showStatus(text:String):void
        {
            message.text = text;
        }
    }
}
