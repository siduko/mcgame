package
{
    import flash.display.Sprite;
    import flash.events.MouseEvent;
    import flash.text.TextField;

    public class QuestPage extends Sprite
    {
        private var runner:QuestRunner;
        private var minHp:TextField = Widgets.input("40", 200, 114, 50, "0-9", 2);
        private var minFree:TextField = Widgets.input("2", 200, 144, 50, "0-9", 2);
        private var message:TextField = Widgets.label("Chưa chạy.", 10, 280, 340, 56, 0x7CFF7C);
        private var teleport:Sprite = Widgets.checkbox("Tự dùng Tiêu Diêu Phù (hết thì mua, 3 Vàng/lần)", 178, false);
        private var battle:Sprite = Widgets.checkbox("Tự bật auto đánh quái", 206, true);

        public var onBegin:Function;

        public function QuestPage(questRunner:QuestRunner)
        {
            runner = questRunner;
            runner.onStatus = showStatus;
            addChild(Widgets.label("Tự nhận, trả nhiệm vụ Tân Thủ và Chính, đi đánh quái hoặc thu thập vật phẩm rơi từ quái. Dừng khi chết, HP thấp, túi đầy, gặp mục tiêu cần tự làm, không đi tới được hoặc cần lên cấp.", 10, 38, 340, 68, 0xDDF6F6));
            addChild(Widgets.label("Dừng khi HP dưới (%)", 10, 116, 180, 20));
            addChild(minHp);
            addChild(Widgets.label("Túi trống tối thiểu (ô)", 10, 146, 180, 20));
            addChild(minFree);
            addChild(teleport);
            addChild(battle);
            teleport.addEventListener(MouseEvent.CLICK, onCheck);
            battle.addEventListener(MouseEvent.CLICK, onCheck);
            addChild(Widgets.button("Bắt đầu", 90, 70, 244, onStart));
            addChild(Widgets.button("Dừng", 90, 200, 244, onHalt));
            addChild(message);
        }

        private function onCheck(event:MouseEvent):void
        {
            runner.autoTeleport = Widgets.isChecked(teleport);
            runner.autoBattle = Widgets.isChecked(battle);
        }

        private function onStart(event:MouseEvent):void
        {
            if (onBegin != null)
            {
                onBegin();
            }
            runner.minHpPercent = int(minHp.text);
            runner.minFreeSlots = int(minFree.text);
            onCheck(null);
            runner.start();
        }

        private function onHalt(event:MouseEvent):void
        {
            runner.stop();
        }

        private function showStatus(text:String):void
        {
            message.text = text;
        }
    }
}
