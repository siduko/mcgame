package
{
    import flash.display.DisplayObject;
    import flash.display.Sprite;
    import flash.events.MouseEvent;
    import flash.system.ApplicationDomain;
    import flash.text.TextField;
    import flash.utils.getQualifiedClassName;

    public class Panel extends Sprite
    {
        private static const WIDTH:int = 360;
        private static const HEIGHT:int = 350;
        private static const TAB_WIDTH:int = 82;
        private static const TITLES:Array = ["Nhiệm vụ", "Bắt pet"];

        private var runner:QuestRunner;
        private var catcher:PetCatcher;
        private var core:Object;
        private var screenFit:ScreenFit = new ScreenFit();
        private var menuButton:MenuButton = new MenuButton();
        private var domain:ApplicationDomain;
        private var window:Sprite = new Sprite();
        private var heading:TextField = Widgets.label("", 10, 6, WIDTH - 50, 20, 0xFFE27A, 14);
        private var pages:Array;
        private var slotPicker:SlotPicker;
        private var tabs:Array = [];

        public function start(gameCore:Object, gameDomain:ApplicationDomain):void
        {
            core = gameCore;
            runner = new QuestRunner(gameCore, gameDomain);
            runner.stage = stage;
            catcher = new PetCatcher(gameCore, gameDomain);
            catcher.stage = stage;
            removeStalePanels();
            domain = gameDomain;
            screenFit.start(stage, gameDomain);
            build();
            slotPicker = new SlotPicker(gameCore, gameDomain, stage);
        }

        public function dispose():void
        {
            menuButton.detach();
            screenFit.stop();
            if (slotPicker != null)
            {
                slotPicker.dispose();
            }
            if (runner != null)
            {
                runner.onStatus = null;
                runner.stop();
                catcher.onStatus = null;
                catcher.stop();
            }
        }

        private function removeStalePanels():void
        {
            for (var i:int = stage.numChildren - 1; i >= 0; i--)
            {
                var other:DisplayObject = stage.getChildAt(i);
                if (other != this && getQualifiedClassName(other) == getQualifiedClassName(this))
                {
                    stage.removeChildAt(i);
                }
            }
        }

        private function build():void
        {
            if (!menuButton.attach(domain, "Tự Động", onToggle))
            {
                addChild(Widgets.button("Tự Động", 80, 300, 96, onToggle));
            }

            window.x = stage.stageWidth - WIDTH - 120;
            window.y = 140;
            window.visible = false;
            window.graphics.lineStyle(2, 0x6FE3E3);
            window.graphics.beginFill(0x0E3A45, 0.95);
            window.graphics.drawRoundRect(0, 0, WIDTH, HEIGHT, 12);
            window.graphics.endFill();
            addChild(window);

            var title:Sprite = new Sprite();
            title.graphics.beginFill(0x17616B);
            title.graphics.drawRect(2, 2, WIDTH - 4, 28);
            title.graphics.endFill();
            title.addChild(heading);
            title.addEventListener(MouseEvent.MOUSE_DOWN, onDrag);
            title.addEventListener(MouseEvent.MOUSE_UP, onDrop);
            window.addChild(title);
            window.addChild(Widgets.button("X", 24, WIDTH - 30, 5, onToggle));

            var quest:QuestPage = new QuestPage(runner);
            var catching:CatchPage = new CatchPage(core, catcher);
            quest.onBegin = catcher.stop;
            catching.onBegin = runner.stop;
            pages = [quest, catching];
            for (var i:int = 0; i < pages.length; i++)
            {
                window.addChild(pages[i]);
                var tab:Sprite = Widgets.button(TITLES[i], TAB_WIDTH - 4, -TAB_WIDTH, 36 + i * 30, onTab);
                tabs.push(tab);
                window.addChild(tab);
            }
            select(0);
        }

        private function select(index:int):void
        {
            for (var i:int = 0; i < pages.length; i++)
            {
                pages[i].visible = i == index;
                tabs[i].alpha = i == index ? 1 : 0.6;
            }
            heading.text = "Tự Động - " + TITLES[index];
        }

        private function onTab(event:MouseEvent):void
        {
            select(tabs.indexOf(event.currentTarget));
        }

        private function onToggle(event:MouseEvent):void
        {
            window.visible = !window.visible;
        }

        private function onDrag(event:MouseEvent):void
        {
            window.startDrag();
        }

        private function onDrop(event:MouseEvent):void
        {
            window.stopDrag();
        }
    }
}
