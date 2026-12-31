package
{
    import flash.display.DisplayObject;
    import flash.display.DisplayObjectContainer;
    import flash.display.Loader;
    import flash.events.Event;
    import flash.events.IOErrorEvent;
    import flash.events.TimerEvent;
    import flash.net.URLLoader;
    import flash.net.URLRequest;
    import flash.system.ApplicationDomain;
    import flash.system.LoaderContext;
    import flash.text.TextField;
    import flash.text.TextFieldAutoSize;
    import flash.text.TextFormat;
    import flash.utils.Timer;
    import flash.utils.getQualifiedClassName;
    import flash.utils.getTimer;

    public class AutoBoot extends GameLoader
    {
        private static const CORE_CLASS:String = "com.qeedoo.game.system.Core";
        private static const GAME_PACKAGE:String = "com.qeedoo.";
        private static const MODULE_DIR:String = "auto/";

        private var status:TextField = new TextField();
        private var poller:Timer = new Timer(2000);
        private var core:Object;
        private var gameDomain:ApplicationDomain;
        private var module:Object;
        private var moduleName:String;

        public function AutoBoot()
        {
            try
            {
                super();
            }
            catch (error:Error)
            {
                trace("[auto] boot: " + error.getStackTrace());
            }
            status.defaultTextFormat = new TextFormat("Arial", 12, 0x00FF00, true);
            status.autoSize = TextFieldAutoSize.LEFT;
            status.background = true;
            status.backgroundColor = 0x000000;
            status.selectable = false;
            status.mouseEnabled = false;
            status.x = 300;
            poller.addEventListener(TimerEvent.TIMER, onPoll);
            poller.start();
        }

        private function onPoll(event:TimerEvent):void
        {
            if (stage == null)
            {
                return;
            }
            try
            {
                if (core == null)
                {
                    findCore(stage);
                    return;
                }
                if (core.player == null || !core.player.name)
                {
                    return;
                }
                checkVersion();
            }
            catch (error:Error)
            {
                report(error.getStackTrace());
            }
        }

        private function report(message:String):void
        {
            trace("[auto] " + message);
            status.text = "AutoBoot: " + message;
            stage.addChild(status);
        }

        private function findCore(target:DisplayObject):void
        {
            if (target == null || core != null)
            {
                return;
            }
            if (getQualifiedClassName(target).indexOf(GAME_PACKAGE) == 0 && target.loaderInfo != null && target.loaderInfo.applicationDomain.hasDefinition(CORE_CLASS))
            {
                gameDomain = target.loaderInfo.applicationDomain;
                core = Object(gameDomain.getDefinition(CORE_CLASS)).getInstance();
                return;
            }
            var container:DisplayObjectContainer = target as DisplayObjectContainer;
            if (container == null)
            {
                return;
            }
            for (var i:int = 0; i < container.numChildren; i++)
            {
                findCore(container.getChildAt(i));
            }
        }

        private function checkVersion():void
        {
            var request:URLLoader = new URLLoader();
            request.addEventListener(Event.COMPLETE, onVersion);
            request.addEventListener(IOErrorEvent.IO_ERROR, onError);
            request.load(new URLRequest(MODULE_DIR + "version.txt?t=" + getTimer()));
        }

        private function onVersion(event:Event):void
        {
            var latest:String = String(URLLoader(event.target).data).split(/\s/)[0];
            if (!latest || latest == moduleName)
            {
                return;
            }
            moduleName = latest;
            var loader:Loader = new Loader();
            loader.contentLoaderInfo.addEventListener(Event.COMPLETE, onModule);
            loader.contentLoaderInfo.addEventListener(IOErrorEvent.IO_ERROR, onError);
            loader.load(new URLRequest(MODULE_DIR + latest), new LoaderContext(false, new ApplicationDomain(ApplicationDomain.currentDomain)));
        }

        private function onModule(event:Event):void
        {
            try
            {
                if (module != null)
                {
                    module.dispose();
                    stage.removeChild(DisplayObject(module));
                    module = null;
                }
                var next:Object = event.target.content;
                stage.addChild(DisplayObject(next));
                next.start(core, gameDomain);
                module = next;
                if (status.parent != null)
                {
                    status.parent.removeChild(status);
                }
            }
            catch (error:Error)
            {
                report(error.getStackTrace());
            }
        }

        private function onError(event:IOErrorEvent):void
        {
            moduleName = null;
            report(event.text);
        }
    }
}
