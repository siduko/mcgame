package
{
    import flash.display.Stage;
    import flash.display.StageAlign;
    import flash.display.StageScaleMode;
    import flash.events.TimerEvent;
    import flash.system.ApplicationDomain;
    import flash.utils.Timer;
    import flash.utils.getQualifiedClassName;

    public class ScreenFit
    {
        private static const BOTTOM_MARGIN:int = 12;

        private var stage:Stage;
        private var targets:Array = [];
        private var timer:Timer = new Timer(300);
        private var width:int;
        private var height:int;

        public function start(gameStage:Stage, domain:ApplicationDomain):void
        {
            var application:Object = Object(domain.getDefinition("mx.core.Application")).application;
            if (application == null)
            {
                return;
            }
            stage = gameStage;
            stage.scaleMode = StageScaleMode.NO_SCALE;
            stage.align = StageAlign.TOP_LEFT;
            targets = [application];
            for (var i:int = 0; i < application.numChildren; i++)
            {
                var child:Object = application.getChildAt(i);
                var type:String = getQualifiedClassName(child);
                if (type.indexOf("StageContainer") >= 0 || type.indexOf("UIContainer") >= 0)
                {
                    targets.push(child);
                }
            }
            timer.addEventListener(TimerEvent.TIMER, onTick);
            timer.start();
            onTick(null);
        }

        public function stop():void
        {
            timer.stop();
        }

        private function onTick(event:TimerEvent):void
        {
            if (stage.stageWidth == width && stage.stageHeight == height)
            {
                return;
            }
            width = stage.stageWidth;
            height = stage.stageHeight;
            for each (var target:Object in targets)
            {
                target.width = width;
                target.height = height - BOTTOM_MARGIN;
            }
        }
    }
}
