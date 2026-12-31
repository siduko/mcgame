package
{
    import flash.utils.getQualifiedClassName;

    public class AutoBattle
    {
        public static function enable(core:Object, viewManager:Object, stage:Object):void
        {
            var panel:Object = core.view.getUI(viewManager.PANEL_BATTLEAUTO);
            if (panel == null || panel.auto)
            {
                return;
            }
            var bar:Object = findByClass(stage, "::AutoBattleCanva");
            if (bar != null)
            {
                bar.__changBtn_click(null);
            }
            else
            {
                panel.startAuto();
                panel.hide();
            }
        }

        private static function findByClass(target:Object, suffix:String):Object
        {
            var name:String = getQualifiedClassName(target);
            var at:int = name.indexOf(suffix);
            if (at >= 0 && at == name.length - suffix.length)
            {
                return target;
            }
            if ("numChildren" in target)
            {
                for (var i:int = 0; i < target.numChildren; i++)
                {
                    var child:Object = target.getChildAt(i);
                    var found:Object = child != null ? findByClass(child, suffix) : null;
                    if (found != null)
                    {
                        return found;
                    }
                }
            }
            return null;
        }
    }
}
